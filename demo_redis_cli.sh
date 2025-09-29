#!/bin/bash

echo "mredis服务器演示 - 使用redis-cli测试"

# 启动服务器
echo "1. 启动mredis服务器..."
./mredis server &
SERVER_PID=$!
sleep 2

echo "
服务器已在后台启动，PID为 $SERVER_PID
监听端口: 8080

现在你可以打开另一个终端窗口，执行以下命令来测试：

  redis-cli -p 8080
  127.0.0.1:8080> SET name redis
  OK
  127.0.0.1:8080> GET name
  \"redis\"
  127.0.0.1:8080> DEL name
  (integer) 1
  127.0.0.1:8080> PING
  PONG
  127.0.0.1:8080> QUIT
  OK

按Enter键停止服务器...
"
read

# 停止服务器
echo "停止服务器..."
kill $SERVER_PID

echo "演示完成"