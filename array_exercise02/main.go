package main
import "fmt"
func main() { 

// 求出一个数组的最大值，并得到对应的下标
// 思路
// 1. 声明一个数组 var intArr[5] = [...]int {1, -1, 9, 90, 11}
// 2. 假定第一个元素就是最大值，下标就0
// 3. 然后从第二个元素开始循环比较，如果发现有更大，则交换
var intArr [6]int = [...]int {1, -1, 9, 90, 11, 9000}
maxVal := intArr[0]
maxValIndex := 0
for i := 1; i < len(intArr); i++ {
    // 然后从第二个元素开始循环比较，如果发现有更大，则交换
    if maxVal < intArr[i] {
        maxVal = intArr[i]
        maxValIndex = i
    }
}
fmt.Printf("maxVal=%v maxValIndex=%v\n", maxVal, maxValIndex)
fmt.Println("--------------------------------------------------------")
// 请求出一个数组的和和平均值。for-range
// 思路
// 1. 就是声明一个数组 var intArr[5] = [...]int {1, -1, 9, 90, 11}
// 2. 求出和sum
// 3. 求出平均值
// 代码
var intArr2 [5]int = [...]int {1, -1, 9, 90, 12}
sum := 0
for _, val := range intArr2 {
    // 累计求和
    sum += val
}

// 如何让平均值保留到小数,在go中两个都要转类型，否则会报错
fmt.Printf("sum=%v 平均值=%v", sum, float64(sum) / float64(len(intArr2)))

}