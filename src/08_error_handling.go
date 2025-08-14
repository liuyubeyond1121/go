package main

import (
	"errors"
	"fmt"
	"os"
)

/*
Go语言基础：错误处理

这个文件展示Go中的错误处理机制：

1. error接口
   - 内置error类型
   - 错误值检查

2. 自定义错误
   - errors.New
   - fmt.Errorf
   - 实现error接口

3. 错误包装
   - %w动词
   - errors.Unwrap
   - errors.Is
   - errors.As

4. panic和recover
   - 异常处理
   - defer+recover
   - panic最佳实践

5. 错误处理模式
   - 错误传递
   - 错误包装
   - 错误日志
*/

// 1. 自定义错误类型
type MyError struct {
	Code    int
	Message string
}

func (e *MyError) Error() string {
	return fmt.Sprintf("错误 %d: %s", e.Code, e.Message)
}

// 2. 创建错误
var ErrNotFound = errors.New("未找到")

// 3. 模拟文件读取函数
func readFile(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		// 包装原始错误
		return nil, fmt.Errorf("读取文件 %s 失败: %w", path, err)
	}
	return data, nil
}

func main() {
	// 4. 基本错误处理
	if _, err := readFile("nonexistent.txt"); err != nil {
		fmt.Println("错误:", err)

		// 5. 检查特定错误
		if errors.Is(err, os.ErrNotExist) {
			fmt.Println("文件不存在")
		}

		// 6. 类型断言
		var pathError *os.PathError
		if errors.As(err, &pathError) {
			fmt.Printf("路径错误: %s, 操作: %s\n", pathError.Path, pathError.Op)
		}
	}

	// 7. 自定义错误
	err := &MyError{Code: 404, Message: "资源不存在"}
	fmt.Println(err)

	// 8. panic和recover
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("从panic恢复:", r)
		}
	}()

	// 9. 触发panic
	panicDemo(false)

	fmt.Println("程序正常结束")
}

func panicDemo(shouldPanic bool) {
	if shouldPanic {
		panic("发生严重错误")
	}
	fmt.Println("正常执行")
}

/*
运行方法：
go run 08_error_handling.go

学习要点：
1. Go使用返回值而不是异常处理错误
2. 错误应该包含足够上下文
3. 使用errors.Is检查特定错误
4. 使用errors.As提取错误详情
5. panic只用于不可恢复的错误
6. 公共API应该返回error而不是panic
7. 使用%w包装错误保留原始错误
*/
