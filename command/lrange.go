package command

import (
	"errors"
	"strconv"
	"mredis/resp"
	"mredis/storage"
)

// LRangeCommand 实现LRANGE命令
type LRangeCommand struct{}

// Name 返回命令名称
func (c *LRangeCommand) Name() string {
	return "LRANGE"
}

// Validate 验证LRANGE命令参数
func (c *LRangeCommand) Validate(args []string) error {
	if len(args) != 4 {
		return errors.New("ERR wrong number of arguments for 'LRANGE' command")
	}
	
	// 验证start和stop参数是否为整数
	if _, err := strconv.Atoi(args[2]); err != nil {
		return errors.New("ERR value is not an integer or out of range")
	}
	
	if _, err := strconv.Atoi(args[3]); err != nil {
		return errors.New("ERR value is not an integer or out of range")
	}
	
	return nil
}

// Execute 执行LRANGE命令
func (c *LRangeCommand) Execute(args []string, db *storage.Storage) resp.Value {
	key := args[1]
	
	start, _ := strconv.Atoi(args[2])
	stop, _ := strconv.Atoi(args[3])
	
	// 获取列表指定范围的元素
	values := db.ListGetRange(key, start, stop)
	
	// 构造响应数组
	respValues := make([]resp.Value, len(values))
	for i, value := range values {
		respValues[i] = resp.NewBulkString(value)
	}
	
	return resp.NewArray(respValues)
}