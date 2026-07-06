package practice

import "testing"

// ==================== 1. 反射读取 Tag ====================

type Config struct {
    Host string `env:"HOST" default:"localhost"`
    Port int    `env:"PORT" default:"8080"`
}

// 实现 ReadConfigTags(i any) map[string]map[string]string
// 返回 struct 字段的标签映射：字段名 -> {tag名 -> tag值}
// 例如 Config.Host -> {"env": "HOST", "default": "localhost"}
func ReadConfigTags(i any) map[string]map[string]string {
    // TODO: 实现你的代码
    return nil
}

func TestReadConfigTags(t *testing.T) {
    tags := ReadConfigTags(Config{})
    hostTags := tags["Host"]
    if hostTags["env"] != "HOST" {
        t.Errorf("Host env tag = %s, want HOST", hostTags["env"])
    }
    if hostTags["default"] != "localhost" {
        t.Errorf("Host default tag = %s, want localhost", hostTags["default"])
    }

    portTags := tags["Port"]
    if portTags["env"] != "PORT" {
        t.Errorf("Port env tag = %s, want PORT", portTags["env"])
    }
}

// ==================== 2. 反射调用方法 ====================

type Calculator struct{}

func (c Calculator) Add(a, b int) int { return a + b }
func (c Calculator) Mul(a, b int) int { return a * b }

// 实现 CallMethod(i any, methodName string, args ...int) (int, error)
// 通过反射调用 struct 的方法，args 传入 int 参数
func CallMethod(i any, methodName string, args ...int) (int, error) {
    // TODO: 实现你的代码
    return 0, nil
}

func TestCallMethod(t *testing.T) {
    calc := Calculator{}

    r, err := CallMethod(calc, "Add", 3, 4)
    if err != nil || r != 7 {
        t.Errorf("Add(3,4) = %d, %v, want 7, nil", r, err)
    }

    r, err = CallMethod(calc, "Mul", 3, 4)
    if err != nil || r != 12 {
        t.Errorf("Mul(3,4) = %d, %v, want 12, nil", r, err)
    }
}
