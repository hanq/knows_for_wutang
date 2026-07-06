package practice

import "testing"

// ==================== 1. 变量与函数 ====================

// 实现可变参数求和 Sum(nums ...int) int
func Sum(nums ...int) int {
    // TODO: 实现你的代码
    return 0
}

func TestSum(t *testing.T) {
    if Sum(1, 2, 3) != 6 {
        t.Errorf("Sum(1,2,3) = %d, want 6", Sum(1, 2, 3))
    }
    if Sum() != 0 {
        t.Errorf("Sum() = %d, want 0", Sum())
    }
    if Sum(-1, 0, 1) != 0 {
        t.Errorf("Sum(-1,0,1) = %d, want 0", Sum(-1, 0, 1))
    }
}

// 实现斐波那契数列 Fibonacci(n int) []int
// Fibonacci(6) -> [0, 1, 1, 2, 3, 5]
func Fibonacci(n int) []int {
    // TODO: 实现你的代码
    return nil
}

func TestFibonacci(t *testing.T) {
    r := Fibonacci(6)
    expected := []int{0, 1, 1, 2, 3, 5}
    if len(r) != len(expected) {
        t.Fatalf("len=%d, want %d", len(r), len(expected))
    }
    for i, v := range expected {
        if r[i] != v {
            t.Errorf("Fibonacci(6)[%d] = %d, want %d", i, r[i], v)
        }
    }
    if len(Fibonacci(0)) != 0 {
        t.Error("Fibonacci(0) should return empty slice")
    }
}

// ==================== 2. 错误处理 ====================

func Divide(a, b float64) (float64, error) {
    // TODO: 实现你的代码，b==0时返回error
    return 0, nil
}

func TestDivide(t *testing.T) {
    r, err := Divide(10, 2)
    if err != nil || r != 5.0 {
        t.Errorf("Divide(10,2) = %f, %v, want 5.0, nil", r, err)
    }
    _, err = Divide(1, 0)
    if err == nil {
        t.Error("Divide(1,0) should return error")
    }
}

// ==================== 3. 控制流 ====================

func FizzBuzz(n int) []string {
    // TODO: 3倍数->Fizz, 5倍数->Buzz, 15倍数->FizzBuzz
    return nil
}

func TestFizzBuzz(t *testing.T) {
    r := FizzBuzz(5)
    expected := []string{"1", "2", "Fizz", "4", "Buzz"}
    for i, v := range expected {
        if r[i] != v {
            t.Errorf("FizzBuzz[%d] = %s, want %s", i, r[i], v)
        }
    }
    if FizzBuzz(15)[14] != "FizzBuzz" {
        t.Error("FizzBuzz(15)[14] should be FizzBuzz")
    }
}
