package command

import (
	"mredis/resp"
	"mredis/storage"
)

// QuitCommand 实现QUIT命令
type QuitCommand struct{}

// Name 返回命令名称
func (c *QuitCommand) Name() string {
	return "QUIT"
}

// Validate 验证QUIT命令参数
func (c *QuitCommand) Validate(args []string) error {
	// QUIT命令可以不带参数
	return nil
}

// Execute 执行QUIT命令
func (c *QuitCommand) Execute(args []string, db *storage.Storage) resp.Value {
	return resp.NewSimpleString("OK")
}