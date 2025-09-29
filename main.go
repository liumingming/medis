package main

import (
	"fmt"
	"os"

	"mredis/client"
	"mredis/server"
)

// main 程序入口点
// 启动Redis服务端或客户端
func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage:")
		fmt.Println("  go run main.go server  - 启动服务端")
		fmt.Println("  go run main.go client  - 启动客户端")
		return
	}

	switch os.Args[1] {
	case "server":
		server.Start()
	case "client":
		client.Start()
	default:
		fmt.Println("Unknown command:", os.Args[1])
	}
}