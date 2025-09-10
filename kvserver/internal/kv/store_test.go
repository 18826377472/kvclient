package kv

import (
    "strconv"
    "sync"
    "testing"
)

func TestSetAndGet(t *testing.T) {
    s := NewKVStore()
    s.Set("a", "1")
    if v, ok := s.Get("a"); !ok || v != "1" {
        t.Fatalf("expected (ok=true,value=1), got (ok=%v,value=%q)", ok, v)
    }
    if _, ok := s.Get("missing"); ok {
        t.Fatalf("expected missing key to be not found")
    }
}

func TestConcurrentAccess(t *testing.T) {
    s := NewKVStore()
    const goroutines = 16
    const iterations = 1000
    var wg sync.WaitGroup
    wg.Add(goroutines)
    for g := 0; g < goroutines; g++ {
        go func(id int) {
            defer wg.Done()
            for i := 0; i < iterations; i++ {
                key := "k" + strconv.Itoa(i)
                s.Set(key, strconv.Itoa(id))
                if _, _ = s.Get(key); false { // 读取以触发并发路径
                }
            }
        }(g)
    }
    wg.Wait()
    // 简单一致性检查
    for i := 0; i < iterations; i++ {
        key := "k" + strconv.Itoa(i)
        if _, ok := s.Get(key); !ok {
            t.Fatalf("expected key %q to exist", key)
        }
    }
}


