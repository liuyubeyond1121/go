package main

import "fmt"

/*
Go语言基础：控制流

这个文件展示Go中的控制流结构：

1. if/else条件语句
   - 基本if
   - if带短语句
   - if/else if/else

2. for循环
   - Go只有for循环(没有while)
   - 三种形式：完整for、条件for、无限for
   - range迭代

3. switch语句
   - 基本switch
   - 无表达式switch
   - fallthrough

4. 循环控制
   - break
   - continue

5. defer语句
   - 延迟执行
   - 栈结构(LIFO)
*/

func main() {
	// 1. if/else
	x := 10
	if x > 5 {
		fmt.Println("x大于5")
	} else {
		fmt.Println("x不大于5")
	}

	// if带短语句
	if y := 20; y > 15 {
		fmt.Println("y大于15")
	}

	// 2. for循环
	// 传统for
	for i := 0; i < 3; i++ {
		fmt.Println("传统for循环:", i)
	}

	// while形式
	j := 0
	for j < 3 {
		fmt.Println("while形式循环:", j)
		j++
	}

	// 无限循环
	k := 0
	for {
		if k >= 3 {
			break
		}
		fmt.Println("无限循环:", k)
		k++
	}

	// range迭代
	nums := []int{2, 4, 6}
	for idx, val := range nums {
		fmt.Printf("索引:%d 值:%d\n", idx, val)
	}

	// 3. switch
	day := "周一"
	switch day {
	case "周一":
		fmt.Println("今天是周一")
		fallthrough // 继续执行下一个case
	case "周二":
		fmt.Println("今天是周二")
	default:
		fmt.Println("其他日子")
	}

	// 无表达式switch
	hour := 14
	switch {
	case hour < 12:
		fmt.Println("上午")
	case hour < 18:
		fmt.Println("下午")
	default:
		fmt.Println("晚上")
	}

	// 4. defer
	defer fmt.Println("最后执行1")
	defer fmt.Println("最后执行2")
	fmt.Println("先执行")
}

/*
运行方法：
go run 03_control_flow.go

学习要点：
1. Go的if不需要括号
2. for是唯一的循环结构
3. switch不需要break
4. defer语句按LIFO顺序执行
5. 谨慎使用goto
*/
