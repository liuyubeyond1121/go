package main

import "fmt"

/*
Go语言基础：复合数据类型

这个文件展示Go中的复合数据类型：

1. 数组
   - 固定长度
   - 值类型
   - 初始化方式

2. 切片
   - 动态数组
   - 引用类型
   - 底层数组
   - 常用操作

3. 映射(Map)
   - 键值对集合
   - 引用类型
   - 增删改查

4. 结构体
   - 自定义类型
   - 字段
   - 匿名字段
   - 内存布局

5. 指针
   - 内存地址
   - 指针操作
   - 指针与结构体

6. 类型定义
   - type关键字
   - 类型别名
*/

func main() {
	// 1. 数组
	var arr1 [3]int = [3]int{1, 2, 3}
	arr2 := [...]string{"a", "b", "c"} // 编译器推导长度
	fmt.Println("数组1:", arr1)
	fmt.Println("数组2:", arr2)

	// 2. 切片
	slice1 := []int{1, 2, 3}    // 切片字面量
	slice2 := make([]int, 3, 5) // 长度3,容量5
	slice3 := arr1[:]           // 从数组创建切片

	// 切片操作
	slice1 = append(slice1, 4) // 追加元素
	subSlice := slice1[1:3]    // 子切片
	fmt.Println("切片1:", slice1)
	fmt.Println("切片2:", slice2)
	fmt.Println("切片3:", slice3)
	fmt.Println("子切片:", subSlice)

	// 3. 映射(Map)
	m1 := map[string]int{
		"a": 1,
		"b": 2,
	}
	m2 := make(map[int]string) // 空map
	m2[1] = "one"              // 添加元素

	// map操作
	val, exists := m1["a"] // 检查是否存在
	delete(m1, "b")        // 删除元素
	fmt.Println("映射1:", m1)
	fmt.Println("映射2:", m2)
	fmt.Println("键'a'的值:", val, "是否存在:", exists)

	// 4. 结构体
	type Person struct {
		Name string
		Age  int
	}

	p1 := Person{"张三", 20}
	p2 := Person{Name: "李四", Age: 25} // 命名初始化
	fmt.Println("结构体1:", p1)
	fmt.Println("结构体2:", p2)

	// 5. 指针
	num := 42
	ptr := &num // 获取地址
	*ptr = 100  // 通过指针修改值
	fmt.Println("指针修改后的值:", num)

	// 结构体指针
	pPtr := &p1
	pPtr.Age = 21 // 等同于 (*pPtr).Age
	fmt.Println("通过指针修改结构体:", p1)

	// 6. 类型定义
	type Celsius float64
	type Fahrenheit float64

	var c Celsius = 20.5
	var f Fahrenheit = 68.9
	fmt.Println("温度类型:", c, f)
}

/*
运行方法：
go run 05_composite_types.go

学习要点：
1. 数组是值类型，切片是引用类型
2. 切片有长度和容量概念
3. map必须用make初始化
4. 结构体字段默认零值初始化
5. Go指针不能进行算术运算
6. 类型定义创建新类型
*/
