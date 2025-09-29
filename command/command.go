package command

import (
	"mredis/resp"
	"mredis/storage"
)

// Command 接口定义了所有Redis命令需要实现的方法
type Command interface {
	// Name 返回命令名称
	Name() string
	
	// Validate 验证命令参数
	Validate(args []string) error
	
	// Execute 执行命令
	Execute(args []string, db *storage.Storage) resp.Value
}