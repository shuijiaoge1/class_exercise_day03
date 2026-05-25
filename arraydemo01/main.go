package main
import "fmt"
func main(){
// var nums [10]int
// //定义后数组有初始值
// fmt.Printf("%p\n",&nums) 
// fmt.Printf("%p",&nums[0])
// for i:=0;i<10;i++{
// 	nums[i]=i
// }
// for i:=0;i<10;i++{
// 	fmt.Println(nums[i])
// }
var scores [5]float64
for i:=0;i<len(scores);i++{
	fmt.Printf("请输入第%d个学生的成绩：\n",i+1)
	fmt.Scanln(&scores[i])
}
for i:=0;i<len(scores);i++{
	fmt.Printf("第%d个学生的成绩是：%.2f\n",i+1,scores[i])
}
}