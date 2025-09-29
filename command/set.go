package command

import (
	"errors"
	"mredis/resp"
	"mredis/storage"
)

// SetCommand 实现SET命令
type SetCommand struct{}

// Name 返回命令名称
func (c *SetCommand) Name() string {
	return "SET"
}

// Validate 验证SET命令参数
func (c *SetCommand) Validate(args []string) error {
	if len(args) != 3 {
		return errors.New("ERR wrong number of arguments for 'SET' command")
	}
	return nil
}

// Execute 执行SET命令
func (c *SetCommand) Execute(args []string, db *storage.Storage) resp.Value {
	key := args[1]
	value := args[2]
	db.Set(key, value)
	return resp.NewSimpleString("OK")
}