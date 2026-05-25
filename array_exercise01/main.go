package main
import "fmt"

func main() {
	// 1) 创建一个byte类型的26个元素的数组，分别放置'A'-'Z'。
	// 使用for循环访问所有元素并打印出来.字符数据运算 'A'+1 -> 'B'

	// 思路
	// 1. 声明一个数组 var myChars [26]byte
	// 2. 使用for循环，利用字符可以进行运算的特点来赋值 'A' +1 -> 'B'
	// 3. 使用for打印即可

	// 代码
	var myChars [26]byte
	for i := 0; i < 26; i++ {
		myChars[i] = 'A' + byte(i) // 注意需要将 i 转为 byte
	}

	for i := 0; i < 26; i++ {
		fmt.Printf("%c ", myChars[i])
	}
}
