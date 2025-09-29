# Makefile for mredis

# 默认目标
.PHONY: help
help:
	@echo "可用命令:"
	@echo "  make server     - 启动服务端"
	@echo "  make client     - 启动客户端"
	@echo "  make build      - 编译程序"
	@echo "  make clean      - 清理编译文件"
	@echo "  make test       - 运行功能测试"
	@echo "  make test-resp  - 运行RESP协议测试"
	@echo "  make test-list  - 运行List命令测试"

# 启动服务端
.PHONY: server
server:
	go run main.go server

# 启动客户端
.PHONY: client
client:
	go run main.go client

# 编译程序
.PHONY: build
build:
	go build -o mredis main.go

# 清理编译文件
.PHONY: clean
clean:
	rm -f mredis

# 运行功能测试
.PHONY: test
test:
	./test.sh

# 运行RESP协议测试
.PHONY: test-resp
test-resp:
	./test_resp.sh

# 运行List命令测试
.PHONY: test-list
test-list: build
	@echo "启动服务器进行List命令测试..."
	./mredis server &
	SERVER_PID=$$!
	sleep 2
	@echo "测试List命令..."
	redis-cli -p 8080 LPUSH mylist "item1" "item2" "item3"
	redis-cli -p 8080 RPUSH mylist "item4" "item5"
	redis-cli -p 8080 LLEN mylist
	redis-cli -p 8080 LRANGE mylist 0 -1
	redis-cli -p 8080 LPOP mylist
	redis-cli -p 8080 RPOP mylist
	@echo "停止服务器..."
	kill -9 $$SERVER_PID 2>/dev/null || true

# 默认目标
.DEFAULT_GOAL := help