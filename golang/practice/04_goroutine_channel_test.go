package practice

import (
    "testing"
    "time"
)

// ==================== 1. 生产者-消费者 ====================

// 实现 ProducerConsumer(n int) (sum int)
// 启动 producer goroutine 发送 1..n 到 channel
// consumer goroutine 接收并累加，返回累加结果
func ProducerConsumer(n int) int {
    // TODO: 实现你的代码
    return 0
}

func TestProducerConsumer(t *testing.T) {
    r := ProducerConsumer(10)
    if r != 55 {
        t.Errorf("ProducerConsumer(10) = %d, want 55", r)
    }
    if ProducerConsumer(0) != 0 {
        t.Error("ProducerConsumer(0) should be 0")
    }
}

// ==================== 2. Fan-in 模式 ====================

// 实现 Merge(ch1, ch2 <-chan int) <-chan int
// 将两个 channel 的数据合并到一个 channel
func Merge(ch1, ch2 <-chan int) <-chan int {
    // TODO: 实现你的代码
    return nil
}

func TestMerge(t *testing.T) {
    ch1 := make(chan int, 3)
    ch2 := make(chan int, 3)
    for i := 1; i <= 3; i++ {
        ch1 <- i
        ch2 <- i * 10
    }
    close(ch1); close(ch2)

    result := Merge(ch1, ch2)
    count := 0
    for range result {
        count++
    }
    if count != 6 {
        t.Errorf("Merge should produce 6 values, got %d", count)
    }
}

// ==================== 3. Select 超时 ====================

// 实现 FetchWithTimeout(data chan string, timeout time.Duration) (string, error)
// 从 data 读取数据，超过 timeout 返回错误 "timeout"
func FetchWithTimeout(data <-chan string, timeout time.Duration) (string, error) {
    // TODO: 实现你的代码
    return "", nil
}

func TestFetchWithTimeout_Success(t *testing.T) {
    ch := make(chan string, 1)
    ch <- "hello"
    result, err := FetchWithTimeout(ch, time.Second)
    if err != nil || result != "hello" {
        t.Errorf("got %s, %v, want hello, nil", result, err)
    }
}

func TestFetchWithTimeout_Timeout(t *testing.T) {
    ch := make(chan string)
    _, err := FetchWithTimeout(ch, 10*time.Millisecond)
    if err == nil {
        t.Error("should timeout")
    }
}
