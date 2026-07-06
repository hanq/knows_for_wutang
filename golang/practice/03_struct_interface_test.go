package practice

import (
    "sort"
    "testing"
)

// ==================== 1. Interface ====================

// 定义 Shape 接口（Area() float64），实现 Circle 和 Rectangle
type Shape interface {
    Area() float64
}

type Circle struct {
    Radius float64
}

// TODO: 实现 Circle 的 Area 方法

type Rectangle struct {
    Width, Height float64
}

// TODO: 实现 Rectangle 的 Area 方法

// 实现 TotalArea(shapes ...Shape) float64，累加所有图形的面积
func TotalArea(shapes ...Shape) float64 {
    // TODO: 实现你的代码
    return 0
}

func TestShapeArea(t *testing.T) {
    c := Circle{Radius: 5}
    r := Rectangle{Width: 3, Height: 4}

    // 圆的面积 = pi * r^2，取近似值 78.5
    if a := c.Area(); a < 78.4 || a > 78.6 {
        t.Errorf("Circle Area = %f, want ~78.5", a)
    }
    if a := r.Area(); a != 12.0 {
        t.Errorf("Rectangle Area = %f, want 12.0", a)
    }
}

func TestTotalArea(t *testing.T) {
    total := TotalArea(Circle{Radius: 5}, Rectangle{Width: 3, Height: 4})
    if total < 90.4 || total > 90.6 {
        t.Errorf("TotalArea = %f, want ~90.5", total)
    }
}

// ==================== 2. Sort Interface ====================

type Person struct {
    Name string
    Age  int
}

// 实现按年龄排序：实现 sort.Interface
type ByAge []Person

// TODO: 实现 Len, Less, Swap 方法

func TestSortByAge(t *testing.T) {
    people := []Person{
        {"Alice", 30},
        {"Bob", 25},
        {"Charlie", 35},
    }
    sort.Sort(ByAge(people))

    if people[0].Age != 25 || people[1].Age != 30 || people[2].Age != 35 {
        t.Errorf("SortByAge failed: %v", people)
    }
}
