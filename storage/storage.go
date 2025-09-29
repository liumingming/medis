package storage

import (
	"sync"
	"time"
)

// Storage 内存存储结构体
type Storage struct {
	data      map[string]string
	lists     map[string][]string
	timestamp map[string]time.Time
	mutex     sync.RWMutex
}

// NewStorage 创建新的存储实例
func NewStorage() *Storage {
	return &Storage{
		data:      make(map[string]string),
		lists:     make(map[string][]string),
		timestamp: make(map[string]time.Time),
	}
}

// Set 设置键值对
// 参数:
//   - key: 键
//   - value: 值
func (s *Storage) Set(key, value string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.data[key] = value
	s.timestamp[key] = time.Now()
}

// Get 获取指定键的值
// 参数:
//   - key: 要获取的键
// 返回值:
//   - string: 键对应的值
//   - bool: 键是否存在
func (s *Storage) Get(key string) (string, bool) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	value, exists := s.data[key]
	return value, exists
}

// Delete 删除指定键
// 参数:
//   - key: 要删除的键
// 返回值:
//   - bool: 键是否存在并被删除
func (s *Storage) Delete(key string) bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if _, exists := s.data[key]; exists {
		delete(s.data, key)
		delete(s.timestamp, key)
		return true
	}
	return false
}

// Size 返回存储中的键值对数量
func (s *Storage) Size() int {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	return len(s.data)
}

// ListExists 检查列表键是否存在
func (s *Storage) ListExists(key string) bool {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	_, exists := s.lists[key]
	return exists
}

// ListLength 返回列表的长度
func (s *Storage) ListLength(key string) int {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	if list, exists := s.lists[key]; exists {
		return len(list)
	}
	return 0
}

// ListGetRange 获取列表指定范围的元素
func (s *Storage) ListGetRange(key string, start, stop int) []string {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	if list, exists := s.lists[key]; exists {
		// 处理负数索引
		if start < 0 {
			start = len(list) + start
		}
		if stop < 0 {
			stop = len(list) + stop
		}
		
		// 边界检查
		if start < 0 {
			start = 0
		}
		if stop >= len(list) {
			stop = len(list) - 1
		}
		if start > stop || start >= len(list) {
			return []string{}
		}
		
		return list[start : stop+1]
	}
	return []string{}
}

// ListPushLeft 在列表左侧插入元素
func (s *Storage) ListPushLeft(key string, values ...string) int {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	
	list, exists := s.lists[key]
	if !exists {
		list = []string{}
	}
	
	// 将新元素添加到列表开头
	newList := make([]string, 0, len(values)+len(list))
	newList = append(newList, values...)
	newList = append(newList, list...)
	s.lists[key] = newList
	s.timestamp[key] = time.Now()
	
	return len(newList)
}

// ListPushRight 在列表右侧插入元素
func (s *Storage) ListPushRight(key string, values ...string) int {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	
	list, exists := s.lists[key]
	if !exists {
		list = []string{}
	}
	
	// 将新元素添加到列表末尾
	list = append(list, values...)
	s.lists[key] = list
	s.timestamp[key] = time.Now()
	
	return len(list)
}

// ListPopLeft 从列表左侧弹出元素
func (s *Storage) ListPopLeft(key string) (string, bool) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	
	if list, exists := s.lists[key]; exists && len(list) > 0 {
		value := list[0]
		// 更新列表（移除第一个元素）
		if len(list) == 1 {
			delete(s.lists, key)
			delete(s.timestamp, key)
		} else {
			s.lists[key] = list[1:]
		}
		return value, true
	}
	
	return "", false
}

// ListPopRight 从列表右侧弹出元素
func (s *Storage) ListPopRight(key string) (string, bool) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	
	if list, exists := s.lists[key]; exists && len(list) > 0 {
		value := list[len(list)-1]
		// 更新列表（移除最后一个元素）
		if len(list) == 1 {
			delete(s.lists, key)
			delete(s.timestamp, key)
		} else {
			s.lists[key] = list[:len(list)-1]
		}
		return value, true
	}
	
	return "", false
}

// ListSet 设置列表指定索引的值
func (s *Storage) ListSet(key string, index int, value string) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	
	if list, exists := s.lists[key]; exists {
		// 处理负数索引
		if index < 0 {
			index = len(list) + index
		}
		
		// 边界检查
		if index >= 0 && index < len(list) {
			list[index] = value
			s.timestamp[key] = time.Now()
			return nil
		}
		return ErrIndexOutOfRange
	}
	
	return ErrKeyNotFound
}

// ListInsert 在列表中指定元素前或后插入元素
func (s *Storage) ListInsert(key string, position string, pivot string, value string) int {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	
	if list, exists := s.lists[key]; exists {
		for i, item := range list {
			if item == pivot {
				var newList []string
				if position == "BEFORE" {
					// 在指定元素前插入
					newList = make([]string, len(list)+1)
					copy(newList, list[:i])
					newList[i] = value
					copy(newList[i+1:], list[i:])
				} else {
					// 在指定元素后插入
					newList = make([]string, len(list)+1)
					copy(newList, list[:i+1])
					newList[i+1] = value
					copy(newList[i+2:], list[i+1:])
				}
				s.lists[key] = newList
				s.timestamp[key] = time.Now()
				return len(newList)
			}
		}
		// 没有找到pivot元素
		return -1
	}
	
	return 0
}

// ListRemove 移除列表中指定值的元素
func (s *Storage) ListRemove(key string, count int, value string) int {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	
	if list, exists := s.lists[key]; exists {
		removed := 0
		newList := make([]string, 0, len(list))
		
		if count == 0 {
			// 移除所有匹配的元素
			for _, item := range list {
				if item == value {
					removed++
				} else {
					newList = append(newList, item)
				}
			}
		} else if count > 0 {
			// 从头开始移除count个匹配的元素
			for _, item := range list {
				if item == value && removed < count {
					removed++
				} else {
					newList = append(newList, item)
				}
			}
		} else {
			// 从尾开始移除|count|个匹配的元素
			count = -count
			// 先收集所有元素
			tempList := make([]string, len(list))
			copy(tempList, list)
			
			// 从后往前移除
			for i := len(tempList) - 1; i >= 0 && removed < count; i-- {
				if tempList[i] == value {
					// 从tempList中移除该元素
					tempList = append(tempList[:i], tempList[i+1:]...)
					removed++
				}
			}
			newList = tempList
		}
		
		if removed > 0 {
			if len(newList) == 0 {
				delete(s.lists, key)
				delete(s.timestamp, key)
			} else {
				s.lists[key] = newList
			}
			s.timestamp[key] = time.Now()
		}
		
		return removed
	}
	
	return 0
}

// ListTrim 修剪列表，只保留指定范围内的元素
func (s *Storage) ListTrim(key string, start, stop int) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	
	if list, exists := s.lists[key]; exists {
		// 处理负数索引
		if start < 0 {
			start = len(list) + start
		}
		if stop < 0 {
			stop = len(list) + stop
		}
		
		// 边界检查
		if start < 0 {
			start = 0
		}
		if stop >= len(list) {
			stop = len(list) - 1
		}
		if start > stop || start >= len(list) {
			// 范围无效，删除整个列表
			delete(s.lists, key)
			delete(s.timestamp, key)
			return
		}
		
		s.lists[key] = list[start : stop+1]
		s.timestamp[key] = time.Now()
	}
}

// ListGetByIndex 获取列表指定索引的元素
func (s *Storage) ListGetByIndex(key string, index int) (string, bool) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	
	if list, exists := s.lists[key]; exists {
		// 处理负数索引
		if index < 0 {
			index = len(list) + index
		}
		
		// 边界检查
		if index >= 0 && index < len(list) {
			return list[index], true
		}
	}
	
	return "", false
}

// ErrIndexOutOfRange 索引超出范围错误
var ErrIndexOutOfRange = &ListError{"index out of range"}

// ErrKeyNotFound 键不存在错误
var ErrKeyNotFound = &ListError{"key not found"}

// ListError List操作错误类型
type ListError struct {
	msg string
}

func (e *ListError) Error() string {
	return e.msg
}