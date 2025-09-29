package command

import (
	"errors"
	"mredis/resp"
	"mredis/storage"
)

// RPushCommand 实现RPUSH命令
type RPushCommand struct{}

// Name 返回命令名称
func (c *RPushCommand) Name() string {
	return "RPUSH"
}

// Validate 验证RPUSH命令参数
func (c *RPushCommand) Validate(args []string) error {
	if len(args) < 3 {
		return errors.New("ERR wrong number of arguments for 'RPUSH' command")
	}
	return nil
}

// Execute 执行RPUSH命令
func (c *RPushCommand) Execute(args []string, db *storage.Storage) resp.Value {
	key := args[1]
	values := args[2:]
	
	// 在列表右侧插入元素
	length := db.ListPushRight(key, values...)
	return resp.NewInteger(int64(length))
}