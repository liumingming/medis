package command

import (
	"errors"
	"mredis/resp"
	"mredis/storage"
)

// GetCommand 实现GET命令
type GetCommand struct{}

// Name 返回命令名称
func (c *GetCommand) Name() string {
	return "GET"
}

// Validate 验证GET命令参数
func (c *GetCommand) Validate(args []string) error {
	if len(args) != 2 {
		return errors.New("ERR wrong number of arguments for 'GET' command")
	}
	return nil
}

// Execute 执行GET命令
func (c *GetCommand) Execute(args []string, db *storage.Storage) resp.Value {
	key := args[1]
	if value, exists := db.Get(key); exists {
		return resp.NewBulkString(value)
	}
	return resp.NewNullBulkString()
}