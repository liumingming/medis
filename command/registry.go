package command

import (
	"fmt"
	"strings"
	"mredis/resp"
	"mredis/storage"
)

// commandRegistry 命令注册表
var commandRegistry = make(map[string]Command)

// RegisterCommand 注册命令
func RegisterCommand(cmd Command) {
	commandRegistry[strings.ToUpper(cmd.Name())] = cmd
}

// GetCommandByName 根据名称获取命令实例
func GetCommandByName(name string) (Command, bool) {
        cmd, exists := commandRegistry[strings.ToUpper(name)]
        return cmd, exists
}

// init 初始化所有内置命令
func init() {
	// 注册所有内置命令
	RegisterCommand(&SetCommand{})
	RegisterCommand(&GetCommand{})
	RegisterCommand(&DelCommand{})
	RegisterCommand(&PingCommand{})
	RegisterCommand(&QuitCommand{})
	
	// 注册List相关命令
	RegisterCommand(&LPushCommand{})
	RegisterCommand(&RPushCommand{})
	RegisterCommand(&LPopCommand{})
	RegisterCommand(&RPopCommand{})
	RegisterCommand(&LLenCommand{})
	RegisterCommand(&LRangeCommand{})
}

// ExecuteCommand 执行命令
func ExecuteCommand(args []string, db *storage.Storage) resp.Value {
	if len(args) == 0 {
		return resp.NewError("ERR empty command")
	}
	
	// 获取命令名称
	cmdName := strings.ToUpper(args[0])
	
	// 查找命令
	cmd, exists := GetCommandByName(cmdName)
	if !exists {
		return resp.NewError(fmt.Sprintf("ERR unknown command '%s'", cmdName))
	}
	
	// 验证参数
	if err := cmd.Validate(args); err != nil {
		return resp.NewError(err.Error())
	}
	
	// 执行命令
	return cmd.Execute(args, db)
}