package main
import "fmt"
// 创建切片的3种方式
// 方式1：引用已创建的数组创建切片
func main() {
    var arr [5]int = [...]int{1,2,3,4,5}
    var slice = arr[1:3]
    fmt.Println("arr=", arr)
    fmt.Println("slice=", slice)
    fmt.Println("slice len =", len(slice))
    fmt.Println("slice cap =", cap(slice))

fmt.Println("------------------------------------")
// 方式2：通过make创建切片
// 基本语法：var 切片名 []type = make([]type, len, [cap])

// 案例演示：make创建切片
var slice1 []float64 = make([]float64, 5, 10)
slice1[1] = 10
slice1[3] = 20
// 对于切片，必须make使用.
fmt.Println(slice1)
fmt.Println("slice1的size=", len(slice1))
fmt.Println("slice1的cap=", cap(slice1))
fmt.Println("------------------------------------")
// 方式3：直接定义切片并初始化
// 第3种方式：定义一个切片，直接就指定具体数组，使用原理类似make的方式
var strSlice []string = []string{"tom", "jack", "mary"}
fmt.Println("strSlice=", strSlice)
fmt.Println("strSlice size=", len(strSlice)) // 3
fmt.Println("strSlice cap=", cap(strSlice))   // 3

}