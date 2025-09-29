package command

import (
	"errors"
	"mredis/resp"
	"mredis/storage"
)

// LPushCommand 实现LPUSH命令
type LPushCommand struct{}

// Name 返回命令名称
func (c *LPushCommand) Name() string {
	return "LPUSH"
}

// Validate 验证LPUSH命令参数
func (c *LPushCommand) Validate(args []string) error {
	if len(args) < 3 {
		return errors.New("ERR wrong number of arguments for 'LPUSH' command")
	}
	return nil
}

// Execute 执行LPUSH命令
func (c *LPushCommand) Execute(args []string, db *storage.Storage) resp.Value {
	key := args[1]
	values := args[2:]
	
	// 在列表左侧插入元素
	length := db.ListPushLeft(key, values...)
	return resp.NewInteger(int64(length))
}