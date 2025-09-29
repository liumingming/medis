#!/bin/bash

echo "测试Go TCP Echo程序"

# 检查Go是否安装
if ! command -v go &> /dev/null
then
    echo "错误: 未找到Go命令，请先安装Go"
    exit 1
fi

echo "Go版本:"
go version

# 检查必要的文件是否存在
if [ ! -f "main.go" ] || [ ! -f "server/server.go" ] || [ ! -f "client/client.go" ]; then
    echo "错误: 缺少必要的Go源文件"
    exit 1
fi

echo "所有源文件存在"

# 尝试编译程序
echo "编译程序..."
go build -o mredis main.go

if [ $? -eq 0 ]; then
    echo "程序编译成功"
    ls -l mredis
else
    echo "程序编译失败"
    exit 1
fi

echo "测试脚本执行完成"