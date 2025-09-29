package command

import (
	"errors"
	"mredis/resp"
	"mredis/storage"
)

// LPopCommand 实现LPOP命令
type LPopCommand struct{}

// Name 返回命令名称
func (c *LPopCommand) Name() string {
	return "LPOP"
}

// Validate 验证LPOP命令参数
func (c *LPopCommand) Validate(args []string) error {
	if len(args) < 2 {
		return errors.New("ERR wrong number of arguments for 'LPOP' command")
	}
	// LPOP可以接受count参数，但为了简单起见，我们只支持弹出一个元素
	if len(args) > 3 {
		return errors.New("ERR wrong number of arguments for 'LPOP' command")
	}
	return nil
}

// Execute 执行LPOP命令
func (c *LPopCommand) Execute(args []string, db *storage.Storage) resp.Value {
	key := args[1]
	
	// 从列表左侧弹出元素
	value, exists := db.ListPopLeft(key)
	if !exists {
		return resp.NewNullBulkString()
	}
	
	// 检查是否有count参数
	if len(args) == 3 {
		// 简化实现，只支持弹出一个元素
		// 在完整实现中，这里会处理count参数
	}
	
	return resp.NewBulkString(value)
}