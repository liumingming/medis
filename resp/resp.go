package resp

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// ValueType RESP数据类型
type ValueType int

const (
	SimpleString ValueType = iota // 简单字符串，以+开头
	Error                         // 错误，以-开头
	Integer                       // 整数，以:开头
	BulkString                    // 批量字符串，以$开头
	Array                         // 数组，以*开头
)

// Value RESP值结构
type Value struct {
	Type  ValueType
	Str   string
	Num   int64
	Bulk  string
	Array []Value
}

// RESPParser RESP协议解析器
type RESPParser struct {
	reader *bufio.Reader
}

// NewRESPParser 创建新的RESP解析器
func NewRESPParser(reader *bufio.Reader) *RESPParser {
	return &RESPParser{reader: reader}
}

// Parse 解析RESP协议数据
func (p *RESPParser) Parse() (Value, error) {
	// 读取第一个字节确定类型
	b, err := p.reader.ReadByte()
	if err != nil {
		return Value{}, err
	}

	switch b {
	case '+':
		return p.parseSimpleString()
	case '-':
		return p.parseError()
	case ':':
		return p.parseInteger()
	case '$':
		return p.parseBulkString()
	case '*':
		return p.parseArray()
	default:
		return Value{}, fmt.Errorf("未知的RESP类型: %c", b)
	}
}

// parseSimpleString 解析简单字符串
func (p *RESPParser) parseSimpleString() (Value, error) {
	line, err := p.readLine()
	if err != nil {
		return Value{}, err
	}
	return Value{Type: SimpleString, Str: line}, nil
}

// parseError 解析错误
func (p *RESPParser) parseError() (Value, error) {
	line, err := p.readLine()
	if err != nil {
		return Value{}, err
	}
	return Value{Type: Error, Str: line}, nil
}

// parseInteger 解析整数
func (p *RESPParser) parseInteger() (Value, error) {
	line, err := p.readLine()
	if err != nil {
		return Value{}, err
	}
	num, err := strconv.ParseInt(line, 10, 64)
	if err != nil {
		return Value{}, err
	}
	return Value{Type: Integer, Num: num}, nil
}

// parseBulkString 解析批量字符串
func (p *RESPParser) parseBulkString() (Value, error) {
	line, err := p.readLine()
	if err != nil {
		return Value{}, err
	}

	length, err := strconv.Atoi(line)
	if err != nil {
		return Value{}, err
	}

	if length == -1 {
		// Null 批量字符串
		return Value{Type: BulkString, Bulk: ""}, nil
	}

	// 读取指定长度的数据
	buf := make([]byte, length+2) // +2 for \r\n
	_, err = io.ReadFull(p.reader, buf)
	if err != nil {
		return Value{}, err
	}

	// 检查结尾是否为\r\n
	if buf[length] != '\r' || buf[length+1] != '\n' {
		return Value{}, fmt.Errorf("批量字符串格式错误")
	}

	return Value{Type: BulkString, Bulk: string(buf[:length])}, nil
}

// parseArray 解析数组
func (p *RESPParser) parseArray() (Value, error) {
	line, err := p.readLine()
	if err != nil {
		return Value{}, err
	}

	length, err := strconv.Atoi(line)
	if err != nil {
		return Value{}, err
	}

	if length == -1 {
		// Null 数组
		return Value{Type: Array, Array: nil}, nil
	}

	// 解析数组元素
	array := make([]Value, length)
	for i := 0; i < length; i++ {
		val, err := p.Parse()
		if err != nil {
			return Value{}, err
		}
		array[i] = val
	}

	return Value{Type: Array, Array: array}, nil
}

// readLine 读取一行数据（去除\r\n）
func (p *RESPParser) readLine() (string, error) {
	line, err := p.reader.ReadString('\n')
	if err != nil {
		return "", err
	}

	// 去除\r\n
	line = strings.TrimSuffix(line, "\r\n")
	line = strings.TrimSuffix(line, "\n")
	return line, nil
}

// Serialize 序列化Value为RESP协议格式
func Serialize(val Value) string {
	switch val.Type {
	case SimpleString:
		return "+" + val.Str + "\r\n"
	case Error:
		return "-" + val.Str + "\r\n"
	case Integer:
		return ":" + strconv.FormatInt(val.Num, 10) + "\r\n"
	case BulkString:
		if val.Bulk == "" && val.Str == "" {
			return "$-1\r\n"
		}
		str := val.Bulk
		if str == "" {
			str = val.Str
		}
		return "$" + strconv.Itoa(len(str)) + "\r\n" + str + "\r\n"
	case Array:
		if val.Array == nil {
			return "*-1\r\n"
		}
		result := "*" + strconv.Itoa(len(val.Array)) + "\r\n"
		for _, v := range val.Array {
			result += Serialize(v)
		}
		return result
	default:
		return "-ERR unknown type\r\n"
	}
}

// NewSimpleString 创建简单字符串Value
func NewSimpleString(s string) Value {
	return Value{Type: SimpleString, Str: s}
}

// NewError 创建错误Value
func NewError(s string) Value {
	return Value{Type: Error, Str: s}
}

// NewInteger 创建整数Value
func NewInteger(n int64) Value {
	return Value{Type: Integer, Num: n}
}

// NewBulkString 创建批量字符串Value
func NewBulkString(s string) Value {
	return Value{Type: BulkString, Bulk: s}
}

// NewArray 创建数组Value
func NewArray(arr []Value) Value {
	return Value{Type: Array, Array: arr}
}

// NewNullBulkString 创建空批量字符串Value
func NewNullBulkString() Value {
	return Value{Type: BulkString, Bulk: ""}
}

// NewNullArray 创建空数组Value
func NewNullArray() Value {
	return Value{Type: Array, Array: nil}
}