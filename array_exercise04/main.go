package main
import (
    "fmt"
    "math/rand"
    "time"
)
// 要求：随机生成五个数，并将其反转打印
// 思路
// 1. 随机生成五个数，rand.Intn() 函数
// 2. 当我们得到随机数后，就放到一个数组 int数组
// 3. 反转打印，交换的次数是 len / 2(奇数偶数都是，可以自己思考)，倒数第一个和第一个元素交换，倒数第2个和第2个元素交换
func main(){
var intArr3 [5]int
// 为了每次生成的随机数不一样，我们需要给一个seed值
len := len(intArr3)

rand.Seed(time.Now().UnixNano())
for i := 0; i < len; i++ {
    intArr3[i] = rand.Intn(100) // 0 <= n < 100
}
fmt.Println("反转打印前=", intArr3)

// 反转打印，交换的次数是 len / 2
// 倒数第一个和第一个元素交换，倒数第2个和第2个元素交换
temp := 0 // 做一个临时变量
for i := 0; i < len / 2; i++ {
    temp = intArr3[len - 1 - i]
    intArr3[len - 1 - i] = intArr3[i]
    intArr3[i] = temp
}
fmt.Println("反转打印后=", intArr3)
}
