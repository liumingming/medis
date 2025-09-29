#!/bin/bash

echo "使用redis-cli测试RESP协议实现"

# 启动服务器
echo "启动服务器..."
./mredis server &
SERVER_PID=$!
sleep 2

# 使用管道模式测试所有命令
echo "测试所有命令..."
RESULT=$(echo -e "SET name redis\nGET name\nDEL name\nPING\nQUIT" | redis-cli -p 8080 --pipe)
echo "$RESULT"

# 停止服务器
echo "停止服务器..."
kill $SERVER_PID

echo "测试完成"