package command

import (
	"errors"
	"mredis/resp"
	"mredis/storage"
)

// RPopCommand 实现RPOP命令
type RPopCommand struct{}

// Name 返回命令名称
func (c *RPopCommand) Name() string {
	return "RPOP"
}

// Validate 验证RPOP命令参数
func (c *RPopCommand) Validate(args []string) error {
	if len(args) < 2 {
		return errors.New("ERR wrong number of arguments for 'RPOP' command")
	}
	// RPOP可以接受count参数，但为了简单起见，我们只支持弹出一个元素
	if len(args) > 3 {
		return errors.New("ERR wrong number of arguments for 'RPOP' command")
	}
	return nil
}

// Execute 执行RPOP命令
func (c *RPopCommand) Execute(args []string, db *storage.Storage) resp.Value {
	key := args[1]
	
	// 从列表右侧弹出元素
	value, exists := db.ListPopRight(key)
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