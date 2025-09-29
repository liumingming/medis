package client

import (
	"bufio"
	"fmt"
	"mredis/resp"
	"net"
	"os"
	"strings"
)

// formatRESPResponse 格式化RESP响应为可读字符串
// 参数:
//   - value: RESP值
// 返回值:
//   - string: 格式化后的字符串
func formatRESPResponse(value resp.Value) string {
	switch value.Type {
	case resp.SimpleString:
		return value.Str + "\n"
	case resp.Error:
		return value.Str + "\n"
	case resp.Integer:
		return fmt.Sprintf("%d\n", value.Num)
	case resp.BulkString:
		if value.Bulk == "" {
			return "(nil)\n"
		}
		return value.Bulk + "\n"
	case resp.Array:
		if value.Array == nil {
			return "(nil)\n"
		}
		if len(value.Array) == 0 {
			return "(empty array)\n"
		}
		var result string
		for i, v := range value.Array {
			result += fmt.Sprintf("%d) %s", i+1, formatRESPResponse(v))
		}
		return result
	default:
		return "(unknown type)\n"
	}
}

// Start 启动TCP客户端
// 连接到本地8080端口，发送Redis命令并与服务端交互
func Start() {
	fmt.Println("启动客户端...")
	// 连接到本地8080端口
	conn, err := net.Dial("tcp", "localhost:8080")
	if err != nil {
		fmt.Println("客户端连接失败:", err)
		return
	}
	defer conn.Close()
	fmt.Println("客户端已连接到服务端")

	// 启动goroutine接收服务端消息
	go receiveMessages(conn)

	// 从标准输入读取用户输入并发送到服务端
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("请输入Redis命令 (例如: SET name redis, GET name, DEL name)")
	fmt.Println("支持的命令: SET, GET, DEL, PING, QUIT")
	for scanner.Scan() {
		message := scanner.Text()
		if message == "" {
			continue
		}

		// 将命令转换为RESP格式
		respValue := commandToRESP(message)
		
		// 发送RESP格式的命令到服务端
		_, err := conn.Write([]byte(resp.Serialize(respValue)))
		if err != nil {
			fmt.Println("发送消息失败:", err)
			return
		}

		// 如果是QUIT命令，则退出客户端
		if strings.ToUpper(strings.TrimSpace(message)) == "QUIT" {
			fmt.Println("客户端退出")
			return
		}
	}
}

// commandToRESP 将命令字符串转换为RESP格式
// 参数:
//   - command: 用户输入的命令字符串
// 返回值:
//   - resp.Value: RESP格式的命令
func commandToRESP(command string) resp.Value {
	// 按空格分割命令
	parts := strings.Fields(command)
	
	// 创建RESP数组
	args := make([]resp.Value, len(parts))
	for i, part := range parts {
		args[i] = resp.NewBulkString(part)
	}
	
	return resp.NewArray(args)
}

// receiveMessages 接收服务端消息
// 持续接收服务端发送的RESP格式消息并打印到控制台
func receiveMessages(conn net.Conn) {
	// 创建RESP解析器
	parser := resp.NewRESPParser(bufio.NewReader(conn))
	
	for {
		// 解析服务端发送的RESP消息
		value, err := parser.Parse()
		if err != nil {
			fmt.Println("解析服务端消息失败:", err)
			return
		}
		
		// 格式化并打印响应
		fmt.Print("服务端回显: ", formatRESPResponse(value))
	}
}
