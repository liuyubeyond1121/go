package main

import (
	"fmt"
	"reflect"
	"runtime"
	"testing"
	"time"
)

/*
Go语言高级特性

这个文件展示Go中的高级特性：

1. 反射(reflect)
   - 运行时类型检查
   - 动态调用方法
   - 结构体标签

2. 泛型(Go 1.18+)
   - 类型参数
   - 类型约束
   - 泛型函数和结构体

3. CGO
   - 调用C代码
   - 内存管理
   - 类型转换

4. 汇编集成
   - Go调用汇编
   - 性能关键代码

5. 性能优化
   - 内存分配
   - 减少GC压力
   - 逃逸分析

6. 测试与基准测试
   - 单元测试
   - 基准测试
   - 测试覆盖率

7. 性能分析
   - CPU分析
   - 内存分析
   - 阻塞分析

8. 模块管理
   - go.mod
   - 版本控制
   - 依赖管理
*/

// 1. 反射示例
func reflectDemo() {
	type User struct {
		Name string `json:"name"`
		Age  int    `json:"age"`
	}

	u := User{"张三", 25}
	t := reflect.TypeOf(u)
	v := reflect.ValueOf(u)

	fmt.Println("\n反射示例:")
	fmt.Println("类型:", t.Name())
	fmt.Println("字段数:", t.NumField())

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		value := v.Field(i)
		fmt.Printf("%s (%s) = %v, 标签: %s\n",
			field.Name, field.Type, value.Interface(), field.Tag.Get("json"))
	}
}

// 2. 泛型示例 (Go 1.18+)
func genericDemo() {
	// 泛型函数
	printAny := func[T any](v T) {
		fmt.Printf("泛型值: %v, 类型: %T\n", v, v)
	}

	// 泛型结构体
	type Container[T any] struct {
		Value T
	}

	fmt.Println("\n泛型示例:")
	printAny(42)
	printAny("hello")
	printAny(3.14)

	c1 := Container[int]{Value: 100}
	c2 := Container[string]{Value: "泛型容器"}
	fmt.Printf("容器1: %+v\n", c1)
	fmt.Printf("容器2: %+v\n", c2)
}

// 3. 性能优化示例
func performanceDemo() {
	// 预分配切片
	const size = 1000000
	fmt.Println("\n性能优化示例:")

	// 错误方式: 不断扩容
	start := time.Now()
	var s1 []int
	for i := 0; i < size; i++ {
		s1 = append(s1, i)
	}
	fmt.Println("动态扩容耗时:", time.Since(start))

	// 正确方式: 预分配
	start = time.Now()
	s2 := make([]int, 0, size)
	for i := 0; i < size; i++ {
		s2 = append(s2, i)
	}
	fmt.Println("预分配耗时:", time.Since(start))
}

// 4. 测试示例
func add(a, b int) int {
	return a + b
}

// 测试函数 (go test命令运行)
func TestAdd(t *testing.T) {
	if add(2, 3) != 5 {
		t.Error("期望5, 实际", add(2, 3))
	}
}

// 基准测试函数
func BenchmarkAdd(b *testing.B) {
	for i := 0; i < b.N; i++ {
		add(1, 2)
	}
}

func main() {
	// 运行示例
	reflectDemo()
	genericDemo()
	performanceDemo()

	// 5. 模块管理提示
	fmt.Println("\n模块管理提示:")
	fmt.Println("使用 go mod init 创建模块")
	fmt.Println("使用 go get 添加依赖")
	fmt.Println("使用 go mod tidy 整理依赖")

	// 6. 运行时信息
	fmt.Println("\n运行时信息:")
	fmt.Println("GOMAXPROCS:", runtime.GOMAXPROCS(0))
	fmt.Println("NumCPU:", runtime.NumCPU())
	fmt.Println("Go版本:", runtime.Version())
}

/*
运行方法：
go run 10_advanced_features.go
go test -v 10_advanced_features.go
go test -bench=. 10_advanced_features.go

学习要点：
1. 反射会增加代码复杂度，谨慎使用
2. 泛型需要Go 1.18+版本
3. 性能优化要基于实际分析
4. 测试是保证质量的关键
5. 模块管理简化了依赖管理
6. CGO和汇编用于特定场景
*/
