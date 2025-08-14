package main

import (
	"fmt"
	"math"
	"unsafe"
)

/*
Go语言基础：变量与类型系统

这个文件展示Go中的变量声明和完整类型系统：

1. 变量声明方式
   - var 变量名 类型 = 值
   - 短声明：变量名 := 值
   - 类型推断

2. 完整类型系统
   - 整数: int8,int16,int32,int64,uint8,uint16,uint32,uint64,int,uint,uintptr
   - 浮点: float32,float64
   - 复数: complex64,complex128
   - 布尔: bool
   - 字符串: string
   - 字节: byte(uint8别名)
   - Unicode: rune(int32别名)

3. 类型特性
   - 每种类型的内存大小(unsafe.Sizeof)
   - 取值范围(math包常量)
   - 默认零值

4. 类型操作
   - 显式类型转换
   - 类型别名和自定义类型
   - 复数操作

5. 常量声明
   - const 关键字
   - iota 枚举器
*/

func main() {
	// 1. 变量声明
	var age int = 30
	var name = "张三" // 类型推断
	height := 175.5 // 短声明

	// 打印基本变量
	fmt.Println("\n=== 基本变量 ===")
	fmt.Println("年龄:", age)
	fmt.Println("姓名:", name)
	fmt.Println("身高:", height)

	// 2. 整数类型示例

	var (
		i8  int8   = -128
		i16 int16  = -32768
		i32 int32  = -2147483648
		i64 int64  = -9223372036854775808
		u8  uint8  = 255
		u16 uint16 = 65535
		u32 uint32 = 4294967295
		u64 uint64 = 18446744073709551615
	)

	// 打印整数类型值
	fmt.Println("\n=== 整数类型值 ===")
	fmt.Println("i8:", i8)
	fmt.Println("i16:", i16)
	fmt.Println("i32:", i32)
	fmt.Println("i64:", i64)
	fmt.Println("u8:", u8)
	fmt.Println("u16:", u16)
	fmt.Println("u32:", u32)
	fmt.Println("u64:", u64)

	// 3. 浮点和复数

	var (
		f32  float32    = 3.4028235e38
		f64  float64    = 1.7976931348623157e308
		c64  complex64  = complex(1, 2) // 1+2i
		c128 complex128 = complex(3, 4) // 3+4i
	)

	// 打印浮点和复数
	fmt.Println("\n=== 浮点和复数 ===")
	fmt.Println("f32:", f32)
	fmt.Println("f64:", f64)
	fmt.Println("c64:", c64)
	fmt.Println("c128:", c128)

	// 4. 其他类型
	var (
		isStudent bool    = true
		salary    float64 = 5000.50
		char      rune    = 'A'
		by        byte    = 65
	)

	// 打印其他类型值
	fmt.Println("\n=== 其他类型值 ===")
	fmt.Println("isStudent:", isStudent)
	fmt.Println("salary:", salary)
	fmt.Println("char:", char, "string(char):", string(char))
	fmt.Println("by:", by, "string(by):", string(by))

	// 5. 类型大小和范围

	fmt.Println("\n=== 类型大小和范围 ===")
	fmt.Printf("int8: %d bytes, 范围: %d ~ %d\n", unsafe.Sizeof(i8), -128, 127)
	fmt.Printf("int16: %d bytes, 范围: %d ~ %d\n", unsafe.Sizeof(i16), -32768, 32767)
	fmt.Printf("int32: %d bytes, 范围: %d ~ %d\n", unsafe.Sizeof(i32), -2147483648, 2147483647)
	fmt.Printf("int64: %d bytes, 范围: %d ~ %d\n", unsafe.Sizeof(i64), -9223372036854775808, 9223372036854775807)
	fmt.Printf("float32: %d bytes, 最大值: %g\n", unsafe.Sizeof(f32), math.MaxFloat32)
	fmt.Printf("float64: %d bytes, 最大值: %g\n", unsafe.Sizeof(f64), math.MaxFloat64)

	// 6. 类型转换
	fmt.Println("\n=== 类型转换 ===")
	var x int = 42
	fmt.Println("int转float:", float64(x))
	fmt.Println("int转string:", string(x)) // Unicode字符
	fmt.Println("int转byte:", byte(x))

	// 7. 自定义类型
	type Celsius float64
	type Fahrenheit float64
	var temp1 Celsius = 20.5
	var temp2 Fahrenheit = 68.9
	fmt.Println("\n=== 自定义类型 ===")
	fmt.Println("摄氏温度:", temp1)
	fmt.Println("华氏温度:", temp2)

	// 8. 零值
	fmt.Println("\n=== 零值 ===")
	var (
		zeroInt    int
		zeroFloat  float64
		zeroBool   bool
		zeroString string
	)
	fmt.Printf("int零值: %v\n", zeroInt)
	fmt.Printf("float零值: %v\n", zeroFloat)
	fmt.Printf("bool零值: %v\n", zeroBool)
	fmt.Printf("string零值: %q\n", zeroString)

	// 9. 复数操作
	fmt.Println("\n=== 复数 ===")
	fmt.Println("complex64:", c64)
	fmt.Println("complex128实部:", real(c128))
	fmt.Println("complex128虚部:", imag(c128))

	// 10. 常量
	const PI = 3.14159
	const (
		Sunday  = iota // 0
		Monday         // 1
		Tuesday        // 2
	)
	fmt.Println("\n=== 常量 ===")
	fmt.Println("PI:", PI)
	fmt.Println("星期:", Sunday, Monday, Tuesday)
}

/*
运行方法：
go run 02_variables.go

学习要点：
1. Go是静态类型语言
2. 短声明只能在函数内使用
3. 变量声明后必须使用
4. 常量值在编译时确定
*/
