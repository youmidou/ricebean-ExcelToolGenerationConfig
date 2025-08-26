#!/bin/bash
#chmod u+x *.sh

./ExcelToGoSys

#输出路径bin
output_dir="/Users/yh/Documents/github/phoenix-tudou/config/cfg_sys_json"

# 删除文件夹
if [ -d "$output_dir" ]; then
	echo "Deleting folder..."
	rm -rf "$output_dir"
else
	echo "Folder does not exist."
fi

cp -rf bin/cfg_sys_json "$output_dir/"


#输出路径bin
output_dir="/Users/yh/Documents/github/phoenix-tudou/config/cfg_sys_go"

# 删除文件夹
if [ -d "$output_dir" ]; then
	echo "Deleting folder..."
	rm -rf "$output_dir"
else
	echo "Folder does not exist."
fi

cp -rf bin/cfg_sys_go "$output_dir/"


#rm -r "$output_dir/ExcelConfig/"

#cp -rf bin/cfg_json "$output_dir/cfg_json/"

