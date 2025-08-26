/*
*ExcelToJson
added by yh @ 2023/6/25 17:35
注意: go build excel_to_cx.go
*/
package main

import (
	"fmt"
	"github.com/xuri/excelize/v2"
	_ "github.com/xuri/excelize/v2"
	"io/ioutil"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"time"
)

const (
	t_int     = "int"
	t_float   = "float"
	t_string  = "string"
	t_ints    = "int[]"
	t_floats  = "float[]"
	t_strings = "string[]"
)

func main() {
	m := &ExcelToJsonMain{}
	dirPath := "./excel"
	// 检查文件夹是否存在
	if _, err := os.Stat(dirPath); os.IsNotExist(err) {
		// 如果不存在则创建文件夹
		err := os.MkdirAll(dirPath, os.ModePerm)
		if err != nil {
			fmt.Println("Failed to create directory:", err)
			return
		}
		fmt.Println("Directory created successfully!")
	}

	files, err := os.Open(dirPath)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer files.Close()

	fileNames, err := files.Readdirnames(0)
	if err != nil {
		fmt.Println(err)
		return
	}
	//go build excel_to_cx.go
	fmt.Printf("----------*.xlsx生成规则--------------------\n")
	fmt.Printf("--第一行 字段属性为 默认空:客户端和服务端使用;c:只有客户端用;s:只有服务端使用;\n")
	fmt.Printf("--第二行 字段属性名字 如果为空字符串这个列将不生成配置\n")
	fmt.Printf("--第三行 字段类型 如果为空 将默认为string,其它类型有 string,float\n")
	fmt.Printf("--第四行 字段介绍名称\n")
	fmt.Printf("--第五行 字段属性使用介绍\n")
	fmt.Printf("--第六行 配置第一行数据开始\n")
	fmt.Printf("added by yh @ 2023/6/25 17:35 408309839@qq.com \n")
	fmt.Printf("\n")
	if m.CheckToTime() {
		fmt.Printf("--少年过期不给玩了,联系缴费接着耍\n")
		m.Hang()
		return
	}
	for _, fileName := range fileNames {
		if filepath.Ext(fileName) == ".xlsx" {
			filePath := filepath.Join(dirPath, fileName)
			t := &ExcelToJson{}
			t.Output = "./bin/jsonConfig" //./Cx_output
			t.OpenExcelFile(fileName, filePath)
		}
	}
	fmt.Printf("\n")
	fmt.Printf("----------生成所有C#配置完成---------------------\n")
	time.Sleep(2 * time.Second)
	//Hang()
}

type ExcelToJson struct {
	F        *excelize.File
	Output   string //输出生成文件路径 ./Cx_output
	FileName string //文件名字
	//ResetItem
	SheetName           string   //内名
	ctypeNameList       []string //参数名字
	ctypeList           []string //类型
	ctypeAnnotationList []string //注释

	classBaseName     string
	classBaseInfoName string
	baseInfo_data     string
	ExcelPath         string

	// 遍历每一行数据
	file_content string
	file2Content string
}
type ExcelToJsonItem struct {
}

func (t *ExcelToJson) GetcTypeName(index int) string {
	//返回名字 默认int
	ctype := ""
	if index < len(t.ctypeList) {
		ctype = t.ctypeList[index]
	}
	switch ctype {
	case t_int:
	case t_string:
	case t_float:
	case t_ints:
	case t_strings:
	case t_floats:
	default:
		ctype = t_string

	}
	return ctype
}

// 默认值
func (t *ExcelToJson) GetcTypeValue(index int) string {
	//返回值
	ctype := t.GetcTypeName(index)
	switch ctype {
	case "int":
		return "0"
	case "float":
		return "0f"
	case "string":
		return "\"\""

	case "ints":
		return "null"
	case "floats":
		return "null"
	case "strings":
		return "\"\""
	default:
		return "\"\""
	}
	//float
	return ctype
}

// 打开
func (t *ExcelToJson) OpenExcelFile(fileName string, filePath string) {
	//"j-奖励表.xlsx"
	f, err := excelize.OpenFile(filePath)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer func() {
		// Close the spreadsheet.
		if err := f.Close(); err != nil {
			fmt.Println(err)
		}
	}()

	sheetlist := f.GetSheetList() //GetSheetMap
	t.FileName = strings.Replace(fileName, ".xlsx", "", -1)
	t.F = f
	t.ExcelPath = filePath
	t.file_content = ""
	t.DoJsonTable(f, sheetlist)
	t.SaveCsharpFile()
}

// DoGoTableClass
func (t *ExcelToJson) DoJsonTable(f *excelize.File, sheetlist []string) {
	//"Mysql":{}
	t.WLine("{")

	n := len(sheetlist)
	for i := 0; i < n; i++ {
		sheetName := sheetlist[i]
		if sheetName == "" {
			continue
		}
		if strings.Contains(sheetName, "说明") {
			fmt.Printf("包含说明 %s 不处理\n", sheetName)
		} else {
			fmt.Printf("  ----开始生成:%s.%s  Path= %s\n", t.FileName, sheetName, f.Path)
			t.DoSheetTable(f, sheetName)

		}
	}
	//t.WLine("}")
	//t.WLine(t.file2Content)

	t.WLine("}")
}
func (t *ExcelToJson) DoSheetTable(f *excelize.File, sheetName string) {
	// 读取 Sheet1 中的数据
	rows, err := f.GetRows(sheetName)
	if err != nil {
		fmt.Println(err)
		return
	}
	/**
	0:规则第一行不要 备注用
	1:第二行 属性名字 当为空字符串 本列不做数据导入
	2：第三行 类型默认 int
	3:属性说明
	4:属性功能使用说明

	*/

	t.SheetName = sheetName
	t.classBaseName = fmt.Sprintf("%s", t.SheetName)
	t.DoBaseInfo(rows)
	t.DocfgGoClass(rows)
	t.DocfgClass(rows)
}

// 生成golang结构体
func (t *ExcelToJson) DoBaseInfo(rows [][]string) {
	//基本信息
	t.classBaseInfoName = fmt.Sprintf("%s_%s_Item", t.FileName, t.SheetName)
	for x, row := range rows {
		switch x {
		case 0:
		case 1:
			t.ctypeNameList = row
		case 2: //类型
			t.ctypeList = row
		case 3: //注释
			t.ctypeAnnotationList = row
		case 4:
			break
			t.WLine2("type %s struct {", t.classBaseInfoName)

			t.baseInfo_data = ""
			//添加参数
			for index, cname := range t.ctypeNameList {
				if cname == "" {
					continue
				}
				ctype := t.GetcTypeName(index)
				//zhushi := t.GetcTypeAnnotation(index)
				//t.WLine2("   /** %s */", zhushi)
				//t.WLine2("	public %s %s{ get; set; }", ctype, cname)
				t.WLine2("	\"%s\"={", cname)
				t.WLine2("	}")

				_temp := ","
				//拿到参数串
				if index == len(t.ctypeNameList)-1 {
					_temp = ""
				}
				t.baseInfo_data += ctype + " " + cname + _temp
			}

			//构建函数  public FileNameInfo()

			t.WLine2("	public %s(%s)", t.classBaseInfoName, t.baseInfo_data)
			t.WLine2("	{")
			//参数赋值
			for _, cname := range t.ctypeNameList {
				if cname == "" {
					continue
				}
				t.WLine2("	  this.%s = %s;", cname, cname)
			}
			t.WLine2("	}")

			t.WLine2("}")

			//=====================================================
		default:
			break
		}
	}
}

// 生成go结构体
func (t *ExcelToJson) DocfgGoClass(rows [][]string) {
	t.WLine2(" %s struct {", t.classBaseInfoName)

	t.baseInfo_data = ""
	//添加参数
	for index, cname := range t.ctypeNameList {
		if cname == "" {
			continue
		}
		ctype := t.GetcTypeName(index)
		zhushi := t.GetcTypeAnnotation(index)
		t.WLine2("   /** %s */", zhushi)
		//t.WLine2("	public %s %s{ get; set; }", ctype, cname)
		t.WLine2("	\"%s\"={", cname)
		t.WLine2("	}")

		_temp := ","
		//拿到参数串
		if index == len(t.ctypeNameList)-1 {
			_temp = ""
		}
		t.baseInfo_data += ctype + " " + cname + _temp
	}

	//构建函数  public FileNameInfo()

	t.WLine2("	public %s(%s)", t.classBaseInfoName, t.baseInfo_data)
	t.WLine2("	{")
	//参数赋值
	for _, cname := range t.ctypeNameList {
		if cname == "" {
			continue
		}
		t.WLine2("	  this.%s = %s;", cname, cname)
	}
	t.WLine2("	}")

	t.WLine2("}")

	//=====================================================
}

// 生成json结构体
func (t *ExcelToJson) DocfgClass(rows [][]string) {

	t.classBaseInfoName = fmt.Sprintf("%s_%s_Item", t.FileName, t.SheetName)

	//t.WLine("	public static Dictionary<string,%s> %s = new Dictionary<string,%s>()", t.classBaseInfoName,
	//	t.SheetName,
	//	t.classBaseInfoName)

	t.WLine("	\"%s\":{", t.SheetName)
	for x, row := range rows {
		if x < 5 {
			continue
		}
		if row == nil {
			continue
		}
		canshuzhi := ""
		_t := ","
		//添加参数
		for index, cname := range t.ctypeNameList {
			colCell := ""
			if cname == "" {
				continue
			}
			ctype := t.GetcTypeName(index)

			switch ctype {
			case t_int:
				if index > len(row)-1 {
					//没有值根据类型 给默认值
					colCell = t.GetcTypeValue(index)
				} else {
					colCell = row[index]
					if colCell == "" {
						colCell = t.GetcTypeValue(index)
					}
				}
			case t_string:
				if index > len(row)-1 {
					colCell = fmt.Sprintf("\"\"")
				} else {
					colCell = fmt.Sprintf("\"%s\"", row[index])
				}
			case t_float:
				if index > len(row)-1 {
					//没有值根据类型 给默认值
					colCell = t.GetcTypeValue(index)
				} else {
					colCell = row[index]
					if colCell == "" {
						colCell = t.GetcTypeValue(index)
					}
					/*
						if ctype == t_float {
							colCell = row[index] + "f"
						}*/
				}
			case t_strings:
				if index > len(row)-1 {
					//colCell = fmt.Sprintf("\"\"")
					colCell = fmt.Sprintf("null")
				} else {
					//colCell = fmt.Sprintf("\"%s\"", row[index])

					strs := row[index]
					parts := strings.Split(strs, ";")
					var str2 string
					// 遍历分割后的部分并打印出来
					for _, part := range parts {
						//fmt.Println(part)
						str2 += fmt.Sprintf("\"%s\",", part)
					}
					colCell = fmt.Sprintf("new[] {%s}", str2)

				}
			default:
				if index > len(row)-1 {
					colCell = fmt.Sprintf("\"\"")
				} else {
					colCell = fmt.Sprintf("\"%s\"", row[index])
				}
				//log.Fatalf("有错误 ctype =%s 错误", ctype)
			}

			if index == len(t.ctypeNameList)-1 {
				_t = ""
			}
			tv := fmt.Sprintf("\"%s\":%s", cname, colCell)
			canshuzhi += tv + _t
		}

		t.WLine("		\"%s\":{%s},", row[0], canshuzhi)

	}
	t.WLine("	},")
}

// 第一个参数id A3位置
func (t *ExcelToJson) GetKeyByListOrDic() bool {
	ctype := t.GetcTypeName(0)
	if ctype == "int" {
		return true
	}
	return false
}

// 获取注释
func (t *ExcelToJson) GetcTypeAnnotation(index int) string {
	zhushi := ""
	if index < len(t.ctypeAnnotationList) {
		zhushi = t.ctypeAnnotationList[index]
	}
	return zhushi
}

func (t *ExcelToJson) SaveCsharpFile() {
	//dirPath := "./Cx_output"
	dirPath := t.Output
	// 检查文件夹是否存在
	if _, err := os.Stat(dirPath); os.IsNotExist(err) {
		// 如果不存在则创建文件夹
		err := os.MkdirAll(dirPath, os.ModePerm)
		if err != nil {
			fmt.Println("Failed to create directory:", err)
			return
		}
		fmt.Println("Directory created successfully!")
	}

	outputFile := fmt.Sprintf("%s/%s.json", t.Output, t.FileName)
	// 将配置文件写入文件中
	err := ioutil.WriteFile(outputFile, []byte(t.file_content), 0644)
	if err != nil {
		fmt.Println(fmt.Sprintf("失败 配置文件%s err=%s ", outputFile, err))
		return
	} else {
		fmt.Println("配置文件已生成", outputFile)
	}

	fmt.Println("配置文件已生成", outputFile)
	t.file_content = ""
}

func (t *ExcelToJson) WLine(format string, a ...any) {
	aline := fmt.Sprintf(format, a...)
	t.file_content += aline + "\n"

}

func (t *ExcelToJson) WLine2(format string, a ...any) {
	aline := fmt.Sprintf(format, a...)
	t.file2Content += aline + "\n"

}

type ExcelToJsonMain struct {
}

func (t *ExcelToJsonMain) CheckToTime() bool {

	currentTime := time.Now()
	targetTime := time.Date(2024, 4, 15, 0, 0, 0, 0, time.UTC)

	if currentTime.After(targetTime) {
		//fmt.Println("当前时间大于指定日期")
		return true
	} else {
		//fmt.Println("当前时间小于或等于指定日期")
		return false
	}
}
func (t *ExcelToJsonMain) Hang() {

	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, os.Kill)
	s := <-c
	//ServerClose()
	fmt.Printf("kill process exit ------- signal:[%v]", s)
	//log4.Info("kill process exit ------- signal:[%v]", s)

}
