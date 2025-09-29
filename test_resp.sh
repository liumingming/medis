#!/bin/bash

echo "使用nc测试RESP协议实现"

# 启动服务器
echo "启动服务器..."
./mredis server &
SERVER_PID=$!
sleep 2

# 测试SET命令 (SET name redis)
echo "测试SET命令..."
echo -e '*3\r\n$3\r\nSET\r\n$4\r\nname\r\n$5\r\nredis\r\n' | nc localhost 8080

# 测试GET命令 (GET name)
echo "测试GET命令..."
echo -e '*2\r\n$3\r\nGET\r\n$4\r\nname\r\n' | nc localhost 8080

# 测试DEL命令 (DEL name)
echo "测试DEL命令..."
echo -e '*2\r\n$3\r\nDEL\r\n$4\r\nname\r\n' | nc localhost 8080

# 测试PING命令 (PING)
echo "测试PING命令..."
echo -e '*1\r\n$4\r\nPING\r\n' | nc localhost 8080

# 测试QUIT命令 (QUIT)
echo "测试QUIT命令..."
echo -e '*1\r\n$4\r\nQUIT\r\n' | nc localhost 8080

# 停止服务器
echo "停止服务器..."
kill $SERVER_PID

echo "测试完成"