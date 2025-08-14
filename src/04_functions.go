package main

/*
Go语言基础：函数

这个文件展示Go中的函数使用：

1. 函数声明与调用
   - func关键字
   - 参数列表
   - 返回值

2. 多返回值
   - Go特色功能
   - 常用于返回结果和错误

3. 命名返回值
   - 提高可读性
   - 自动初始化

4. 可变参数
   - ...语法
   - 必须是最后一个参数

5. 匿名函数
   - 立即执行函数
   - 赋值给变量

6. 闭包
   - 访问外部变量
   - 保持状态

7. 递归函数
   - 函数调用自身
   - 退出条件
*/

// 1. 基本函数
func greet(name string) {
	fmt.Println("你好,", name)
}

// 2. 多返回值
func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("除数不能为零")
	}
	return a / b, nil
}

// 3. 命名返回值
func rectangleArea(width, height float64) (area float64) {
	area = width * height
	return // 自动返回命名变量
}

// 4. 可变参数
func sum(numbers ...int) int {
	total := 0
	for _, num := range numbers {
		total += num
	}
	return total
}

func main() {
	// 1. 调用基本函数
	greet("李四")

	// 2. 处理多返回值
	result, err := divide(10, 2)
	if err != nil {
		fmt.Println("错误:", err)
	} else {
		fmt.Println("除法结果:", result)
	}

	// 3. 命名返回值
	area := rectangleArea(5, 4)
	fmt.Println("矩形面积:", area)

	// 4. 可变参数
	fmt.Println("求和:", sum(1, 2, 3, 4, 5))

	// 5. 匿名函数
	func(msg string) {
		fmt.Println("匿名函数:", msg)
	}("立即执行")

	// 6. 闭包
	counter := func() func() int {
		count := 0
		return func() int {
			count++
			return count
		}
	}()
	fmt.Println("计数器:", counter())
	fmt.Println("计数器:", counter())

	// 7. 递归函数
	fmt.Println("5的阶乘:", factorial(5))
}

// 7. 递归函数示例
func factorial(n int) int {
	if n == 0 {
		return 1
	}
	return n * factorial(n-1)
}

/*
运行方法：
go run 04_functions.go

学习要点：
1. 函数是一等公民
2. 错误处理通常作为第二个返回值
3. 闭包可以保持状态
4. 递归要有退出条件
5. 可变参数必须是同类型
*/
