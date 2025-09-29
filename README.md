# mredis - 一个简单的类Redis内存数据库

mredis是一个用Go语言实现的简单的类Redis内存数据库，支持基本的Redis命令和RESP协议。

## 功能特性

- 基于TCP协议的客户端/服务端架构
- 内存键值存储
- 支持的命令:
  - SET: 设置键值对
  - GET: 获取键值
  - DEL: 删除键值对
  - PING: 测试连接
  - QUIT: 退出客户端
  - LPUSH: 在列表左侧插入元素
  - RPUSH: 在列表右侧插入元素
  - LPOP: 从列表左侧弹出元素
  - RPOP: 从列表右侧弹出元素
  - LLEN: 获取列表长度
  - LRANGE: 获取列表指定范围的元素
- 完整的RESP协议实现
- 并发安全的存储机制

## 项目结构

```
mredis/
├── client/     # 客户端实现
├── server/     # 服务端实现
├── storage/    # 内存存储实现
├── resp/       # RESP协议解析器
├── main.go     # 程序入口
└── go.mod      # Go模块定义
```

## 安装和构建

```bash
# 克隆项目
git clone <repository-url>
cd mredis

# 构建项目
go build -o mredis main.go
```

## 使用方法

1. 启动服务端:
   ```bash
   ./mredis server
   ```

2. 在另一个终端启动客户端:
   ```bash
   ./mredis client
   ```

3. 在客户端中输入Redis命令:
   ```
   SET name redis
   GET name
   DEL name
   PING
   QUIT
   LPUSH mylist item1 item2 item3
   RPUSH mylist item4 item5
   LLEN mylist
   LRANGE mylist 0 -1
   LPOP mylist
   RPOP mylist
   ```

## RESP协议实现

本项目完整实现了Redis的RESP协议，包括:

- 简单字符串 (Simple String)
- 错误 (Error)
- 整数 (Integer)
- 批量字符串 (Bulk String)
- 数组 (Array)

客户端和服务端都使用RESP协议进行通信，确保与Redis兼容。

## 测试

### 运行测试脚本
```bash
./test_resp.sh
```

### 使用redis-cli测试
如果你已经安装了redis-cli，可以直接使用它来测试mredis服务器：

1. 启动mredis服务器:
   ```bash
   ./mredis server
   ```

2. 在另一个终端使用redis-cli连接:
   ```bash
   redis-cli -p 8080
   ```

3. 在redis-cli中执行命令:
   ```
   SET name redis
   GET name
   DEL name
   PING
   QUIT
   LPUSH mylist item1 item2 item3
   RPUSH mylist item4 item5
   LLEN mylist
   LRANGE mylist 0 -1
   LPOP mylist
   RPOP mylist
   ```

## 许可证

MIT