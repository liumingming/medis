package command

import (
	"errors"
	"mredis/resp"
	"mredis/storage"
)

// DelCommand 实现DEL命令
type DelCommand struct{}

// Name 返回命令名称
func (c *DelCommand) Name() string {
	return "DEL"
}

// Validate 验证DEL命令参数
func (c *DelCommand) Validate(args []string) error {
	if len(args) != 2 {
		return errors.New("ERR wrong number of arguments for 'DEL' command")
	}
	return nil
}

// Execute 执行DEL命令
func (c *DelCommand) Execute(args []string, db *storage.Storage) resp.Value {
	key := args[1]
	if db.Delete(key) {
		return resp.NewInteger(1)
	}
	return resp.NewInteger(0)
}