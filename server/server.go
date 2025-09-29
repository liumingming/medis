package server

import (
	"bufio"
	"fmt"
	"io"
	"mredis/command"
	"mredis/resp"
	"mredis/storage"
	"net"
	"strings"
)

// db 全局存储实例
var db *storage.Storage

// init 初始化全局存储实例
func init() {
	db = storage.NewStorage()
}

// Start 启动TCP服务端
// 监听本地8080端口，接收客户端连接并处理Redis命令
func Start() {
	fmt.Println("启动服务端...")
	// 监听本地8080端口
	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		fmt.Println("服务端启动失败:", err)
		return
	}
	defer listener.Close()
	fmt.Println("服务端已启动，监听端口 8080")

	// 循环接收客户端连接
	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("接收连接失败:", err)
			continue
		}
		// 为每个客户端连接启动一个goroutine处理
		go handleConnection(conn)
	}
}

// handleConnection 处理客户端连接
// 读取客户端发送的Redis命令并处理
func handleConnection(conn net.Conn) {
	defer conn.Close()
	fmt.Println("新客户端连接:", conn.RemoteAddr())

	// 创建RESP解析器
	parser := resp.NewRESPParser(bufio.NewReader(conn))

	for {
		// 解析客户端发送的RESP命令
		value, err := parser.Parse()
		if err != nil {
			if err != io.EOF {
				fmt.Println("解析客户端消息失败:", err)
			}
			return
		}

		// 处理Redis命令
		response := handleCommand(value)
		_, err = conn.Write([]byte(resp.Serialize(response)))
		if err != nil {
			fmt.Println("发送消息失败:", err)
			return
		}
		
		// 如果是QUIT命令，则关闭连接
		if response.Type == resp.SimpleString && response.Str == "OK" {
			// 检查原始命令是否为QUIT
			if value.Type == resp.Array && len(value.Array) > 0 {
				if cmdValue := value.Array[0]; cmdValue.Type == resp.BulkString {
					if strings.ToUpper(cmdValue.Bulk) == "QUIT" {
						fmt.Println("客户端请求关闭连接")
						return
					}
				}
			}
		}
	}
}

// handleCommand 处理Redis命令
// 参数:
//   - value: 客户端发送的RESP格式命令
// 返回值:
//   - resp.Value: 响应结果
func handleCommand(value resp.Value) resp.Value {
	// 检查是否为数组类型（Redis命令通常以数组形式发送）
	if value.Type != resp.Array {
		return resp.NewError("ERR wrong type, expected array")
	}

	// 检查数组是否为空
	if len(value.Array) == 0 {
		return resp.NewError("ERR empty command")
	}

	// 提取命令和参数
	var args []string
	for _, arg := range value.Array {
		if arg.Type != resp.BulkString {
			return resp.NewError("ERR wrong type, expected bulk string")
		}
		args = append(args, arg.Bulk)
	}

	// 使用命令注册表执行命令
	return command.ExecuteCommand(args, db)
}
