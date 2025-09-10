package kv

import "sync"

// KVStore 是一个并发安全的内存键值存储。
type KVStore struct {
    mu   sync.RWMutex
    data map[string]string
}

// NewKVStore 创建一个新的 KVStore 实例。
func NewKVStore() *KVStore {
    return &KVStore{data: make(map[string]string)}
}

// Set 设置 key 对应的值。
func (s *KVStore) Set(key, value string) {
    s.mu.Lock()
    s.data[key] = value
    s.mu.Unlock()
}

// Get 获取 key 对应的值，第二个返回值表示是否存在。
func (s *KVStore) Get(key string) (string, bool) {
    s.mu.RLock()
    v, ok := s.data[key]
    s.mu.RUnlock()
    return v, ok
}


