package practice

import (
    "context"
    "testing"
    "time"
)

// ==================== 1. Context 超时 ====================

// 实现 SlowOperation(ctx context.Context) (string, error)
// 模拟耗时 100ms 的操作，如果 ctx 取消则返回 ctx.Err()
func SlowOperation(ctx context.Context) (string, error) {
    // TODO: 实现你的代码
    // 提示：用 select + time.After 模拟
    return "done", nil
}

func TestSlowOperation_Success(t *testing.T) {
    ctx := context.Background()
    r, err := SlowOperation(ctx)
    if err != nil || r != "done" {
        t.Errorf("got %s, %v, want done, nil", r, err)
    }
}

func TestSlowOperation_Timeout(t *testing.T) {
    ctx, cancel := context.WithTimeout(context.Background(), 1*time.Millisecond)
    defer cancel()
    _, err := SlowOperation(ctx)
    if err == nil {
        t.Error("should timeout")
    }
}

// ==================== 2. Context 传值 ====================

type contextKey string

const UserIDKey contextKey = "user_id"

// 实现 GetUserID(ctx context.Context) (string, bool)
// 从 ctx 中读取 user_id 的值
func GetUserID(ctx context.Context) (string, bool) {
    // TODO: 实现你的代码
    return "", false
}

func TestGetUserID(t *testing.T) {
    ctx := context.WithValue(context.Background(), UserIDKey, "alice-123")
    id, ok := GetUserID(ctx)
    if !ok || id != "alice-123" {
        t.Errorf("got %s, %v, want alice-123, true", id, ok)
    }

    _, ok = GetUserID(context.Background())
    if ok {
        t.Error("should be false for empty context")
    }
}
