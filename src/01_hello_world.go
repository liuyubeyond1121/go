package main

import "fmt"

/*
Go语言基础：Hello World

这个文件展示Go程序的基本结构：

1. 包声明 (package main)
   - 每个Go文件必须属于一个包
   - main包表示可执行程序
   - 非main包用于创建库

2. 导入语句 (import "fmt")
   - 引入其他包的功能
   - fmt包提供格式化I/O

3. main函数
   - 程序入口点
   - 无参数和返回值
   - 执行完毕后程序退出

4. 语句
   - fmt.Println()输出内容
   - 不需要分号结尾
*/

func main() {
	// 打印Hello World
	fmt.Println("Hello, World!")

	// 多行输出
	fmt.Println("欢迎学习Go语言")
	fmt.Println("这是第一个Go程序")
}

/*
运行方法：
1. 保存文件
2. 终端执行: go run 01_hello_world.go

预期输出：
Hello, World!
欢迎学习Go语言
这是第一个Go程序
*/
