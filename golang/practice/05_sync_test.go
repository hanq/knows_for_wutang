package practice

import (
    "sync"
    "testing"
)

// ==================== 1. Mutex ====================

// 实现并发安全的计数器 Counter
type Counter struct {
    mu sync.Mutex
    n  int
}

func (c *Counter) Inc() {
    // TODO: 实现你的代码
}

func (c *Counter) Value() int {
    // TODO: 实现你的代码
    return 0
}

func TestCounter(t *testing.T) {
    var c Counter
    var wg sync.WaitGroup
    for i := 0; i < 1000; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            c.Inc()
        }()
    }
    wg.Wait()
    if c.Value() != 1000 {
        t.Errorf("counter = %d, want 1000", c.Value())
    }
}

// ==================== 2. Once ====================

var (
    initCount int
    once      sync.Once
)

func InitOnce() int {
    once.Do(func() { initCount++ })
    return initCount
}

func TestInitOnce(t *testing.T) {
    initCount = 0
    once = sync.Once{}

    var wg sync.WaitGroup
    for i := 0; i < 100; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            InitOnce()
        }()
    }
    wg.Wait()
    if initCount != 1 {
        t.Errorf("initCount = %d, want 1", initCount)
    }
}

// ==================== 3. WaitGroup + Pool ====================

// 实现 ParallelProcess(items []int, workers int) int
// 使用 worker pool 模式并行处理 items，返回所有结果之和
// 模拟处理：每个 item 处理耗时 1ms，返回 item * 2
func ParallelProcess(items []int, workers int) int {
    // TODO: 实现你的代码
    return 0
}

func TestParallelProcess(t *testing.T) {
    items := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
    // 总和 = (1+2+...+10) * 2 = 110
    r := ParallelProcess(items, 3)
    if r != 110 {
        t.Errorf("ParallelProcess = %d, want 110", r)
    }
}
