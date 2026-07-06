package practice

import "testing"

// ==================== 1. 切片操作 ====================

// 实现 RemoveDuplicates(nums []int) []int，移除相邻重复元素
func RemoveDuplicates(nums []int) []int {
    // TODO: 实现你的代码
    return nil
}

func TestRemoveDuplicates(t *testing.T) {
    r := RemoveDuplicates([]int{1, 1, 2, 3, 3, 3, 4})
    expected := []int{1, 2, 3, 4}
    if len(r) != len(expected) {
        t.Fatalf("len=%d, want %d", len(r), len(expected))
    }
    for i, v := range expected {
        if r[i] != v {
            t.Errorf("RemoveDuplicates[%d] = %d, want %d", i, r[i], v)
        }
    }
}

// 实现 ReverseSlice(s []int) []int，反转切片（不修改原切片）
func ReverseSlice(s []int) []int {
    // TODO: 实现你的代码
    return nil
}

func TestReverseSlice(t *testing.T) {
    src := []int{1, 2, 3, 4, 5}
    r := ReverseSlice(src)
    expected := []int{5, 4, 3, 2, 1}
    for i, v := range expected {
        if r[i] != v {
            t.Errorf("ReverseSlice[%d] = %d, want %d", i, r[i], v)
        }
    }
    // 验证没修改原切片
    if src[0] != 1 {
        t.Error("ReverseSlice modified the original slice")
    }
}

// ==================== 2. Map 操作 ====================

// 实现 WordCount(s string) map[string]int，统计每个单词出现次数
// 假设单词以空格分隔
func WordCount(s string) map[string]int {
    // TODO: 实现你的代码
    return nil
}

func TestWordCount(t *testing.T) {
    r := WordCount("go go go java go python java")
    if r["go"] != 4 {
        t.Errorf("go count = %d, want 4", r["go"])
    }
    if r["java"] != 2 {
        t.Errorf("java count = %d, want 2", r["java"])
    }
    if r["python"] != 1 {
        t.Errorf("python count = %d, want 1", r["python"])
    }
    if r["rust"] != 0 {
        t.Error("rust should not exist in map")
    }
}

// 实现 TwoSum(nums []int, target int) []int
// 返回两个索引，使 nums[i] + nums[j] == target
func TwoSum(nums []int, target int) []int {
    // TODO: 实现你的代码（要求 O(n) 复杂度）
    return nil
}

func TestTwoSum(t *testing.T) {
    r := TwoSum([]int{2, 7, 11, 15}, 9)
    if len(r) != 2 || (r[0] != 0 && r[1] != 1) && (r[0] != 1 && r[1] != 0) {
        t.Errorf("TwoSum([2,7,11,15], 9) = %v, want [0,1]", r)
    }
}
