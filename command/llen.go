package command

import (
	"errors"
	"mredis/resp"
	"mredis/storage"
)

// LLenCommand 实现LLEN命令
type LLenCommand struct{}

// Name 返回命令名称
func (c *LLenCommand) Name() string {
	return "LLEN"
}

// Validate 验证LLEN命令参数
func (c *LLenCommand) Validate(args []string) error {
	if len(args) != 2 {
		return errors.New("ERR wrong number of arguments for 'LLEN' command")
	}
	return nil
}

// Execute 执行LLEN命令
func (c *LLenCommand) Execute(args []string, db *storage.Storage) resp.Value {
	key := args[1]

	// 获取列表长度
	length := db.ListLength(key)
	return resp.NewInteger(int64(length))
}
