package main

import (
	"fmt"
)

func main() {
	// 演示for-range遍历数组
	heroes := [...]string{"宋江", "吴用", "卢俊义"}
	for index, value := range heroes {
		fmt.Printf("i=%v v=%v\n", index, value)
		
	}
	//如果不想返回某些值可以通过占位符占住
fmt.Println("------------------")
	for _, v := range heroes {
		fmt.Printf("值=%v\n", v)
	}
}
