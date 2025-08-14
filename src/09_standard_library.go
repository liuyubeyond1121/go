package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

/*
Go语言基础：标准库

这个文件展示Go标准库中的常用包：

1. fmt - 格式化I/O
   - Print系列函数
   - Scan系列函数
   - Sprintf格式化

2. os/io - 文件系统操作
   - 文件读写
   - 目录操作
   - 环境变量

3. net/http - HTTP客户端和服务端
   - 创建HTTP服务器
   - 发送HTTP请求
   - 处理请求

4. encoding/json - JSON处理
   - 序列化
   - 反序列化
   - 标签控制

5. time - 时间日期处理
   - 时间获取
   - 时间格式化
   - 定时器

6. strings/strconv - 字符串处理
   - 字符串操作
   - 类型转换

7. sort - 排序
   - 基本排序
   - 自定义排序

8. flag - 命令行参数解析
   - 参数定义
   - 参数解析
*/

// 1. 定义结构体用于JSON演示
type Person struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

func main() {
	// 2. fmt包示例
	fmt.Println("fmt包示例:")
	fmt.Printf("当前时间: %s\n", time.Now().Format("2006-01-02 15:04:05"))

	// 3. os/io包示例
	fmt.Println("\nos包示例:")
	file, err := os.Create("test.txt")
	if err != nil {
		fmt.Println("创建文件失败:", err)
		return
	}
	defer file.Close()

	io.WriteString(file, "这是一个测试文件\n")
	fmt.Println("文件创建成功")

	// 4. net/http包示例
	fmt.Println("\nhttp包示例:")
	go func() {
		http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprintf(w, "欢迎访问! 当前时间: %s", time.Now().Format(time.RFC1123))
		})
		http.ListenAndServe(":8080", nil)
	}()
	time.Sleep(100 * time.Millisecond) // 等待服务器启动

	resp, err := http.Get("http://localhost:8080")
	if err != nil {
		fmt.Println("HTTP请求失败:", err)
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	fmt.Println("HTTP响应:", string(body))

	// 5. encoding/json包示例
	fmt.Println("\njson包示例:")
	p := Person{"张三", 25}
	jsonData, _ := json.Marshal(p)
	fmt.Println("JSON编码:", string(jsonData))

	var p2 Person
	json.Unmarshal(jsonData, &p2)
	fmt.Printf("JSON解码: %+v\n", p2)

	// 6. time包示例
	fmt.Println("\ntime包示例:")
	now := time.Now()
	fmt.Println("当前时间:", now)
	fmt.Println("时间戳:", now.Unix())
	fmt.Println("格式化时间:", now.Format("2006年01月02日"))

	// 7. strings/strconv包示例
	fmt.Println("\nstrings/strconv包示例:")
	s := "hello,world,go"
	parts := strings.Split(s, ",")
	fmt.Println("字符串分割:", parts)

	numStr := "123"
	num, _ := strconv.Atoi(numStr)
	fmt.Println("字符串转整数:", num)

	// 8. sort包示例
	fmt.Println("\nsort包示例:")
	nums := []int{5, 2, 6, 3, 1, 4}
	sort.Ints(nums)
	fmt.Println("排序后的整数:", nums)

	// 9. flag包示例
	fmt.Println("\nflag包示例:")
	name := flag.String("name", "默认名", "用户名")
	age := flag.Int("age", 20, "用户年龄")
	flag.Parse()

	fmt.Printf("命令行参数: name=%s, age=%d\n", *name, *age)
}

/*
运行方法：
go run 09_standard_library.go
go run 09_standard_library.go -name 李四 -age 30

学习要点：
1. 标准库提供了丰富的功能
2. time格式化使用特定日期"2006-01-02"
3. json标签控制字段名
4. flag包简化命令行参数处理
5. http包可以快速创建web服务
6. sort包支持自定义排序规则
*/
