package command

import (
	"mredis/resp"
	"mredis/storage"
)

// PingCommand 实现PING命令
type PingCommand struct{}

// Name 返回命令名称
func (c *PingCommand) Name() string {
	return "PING"
}

// Validate 验证PING命令参数
func (c *PingCommand) Validate(args []string) error {
	// PING命令可以不带参数
	return nil
}

// Execute 执行PING命令
func (c *PingCommand) Execute(args []string, db *storage.Storage) resp.Value {
	return resp.NewSimpleString("PONG")
}