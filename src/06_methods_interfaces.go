package main

import (
	"fmt"
	"math"
)

/*
Go语言基础：方法与接口

这个文件展示Go中的方法和接口：

1. 方法定义
   - 接收者类型
   - 值接收者 vs 指针接收者
   - 方法调用

2. 方法集
   - 值类型和指针类型的方法集
   - 方法调用规则

3. 接口
   - 接口定义
   - 隐式实现
   - 接口变量

4. 空接口
   - interface{}类型
   - 任意类型

5. 类型断言
   - 判断接口实际类型
   - 类型转换

6. 接口组合
   - 接口嵌套
   - 组合复用

7. 多态
   - 接口实现多态
   - 运行时绑定
*/

// 1. 定义结构体
type Rectangle struct {
	width, height float64
}

type Circle struct {
	radius float64
}

// 2. 方法定义 - 值接收者
func (r Rectangle) Area() float64 {
	return r.width * r.height
}

// 3. 方法定义 - 指针接收者
func (c *Circle) Area() float64 {
	return math.Pi * c.radius * c.radius
}

// 4. 接口定义
type Shape interface {
	Area() float64
}

// 5. 打印面积的函数
func printArea(s Shape) {
	fmt.Printf("面积: %.2f\n", s.Area())
}

func main() {
	// 6. 创建结构体实例
	rect := Rectangle{width: 10, height: 5}
	circle := Circle{radius: 7}

	// 7. 调用方法
	fmt.Println("矩形面积:", rect.Area())
	fmt.Println("圆形面积:", circle.Area())

	// 8. 通过接口调用
	printArea(&rect) // 值类型可以自动获取指针接收者方法
	printArea(&circle)

	// 9. 空接口
	var any interface{} = "这是一个字符串"
	fmt.Println("空接口值:", any)

	any = 42
	fmt.Println("空接口值:", any)

	// 10. 类型断言
	if str, ok := any.(string); ok {
		fmt.Println("是字符串:", str)
	} else {
		fmt.Println("不是字符串")
	}

	// 11. 类型开关
	switch v := any.(type) {
	case int:
		fmt.Println("是int类型:", v)
	case string:
		fmt.Println("是string类型:", v)
	default:
		fmt.Println("未知类型")
	}

	// 12. 接口组合
	type ReadWriter interface {
		Shape
		fmt.Stringer
	}
}

/*
运行方法：
go run 06_methods_interfaces.go

学习要点：
1. Go没有类，通过结构体+方法实现面向对象
2. 接口是隐式实现的
3. 指针接收者可以修改原值
4. 空接口可以存储任何值
5. 类型断言用于检查接口值
6. 接口组合实现更复杂的行为
*/
