package main
import "fmt"
//go中函数可以返回多个值
func getsum_and_sub(a,b int)(int,int){
	return a+b,a-b
}
func main(){
	a,b:=getsum_and_sub(10,20)
	fmt.Println(a,b)
	//希望忽略某个返回值可以用_代替
	_,c:=getsum_and_sub(10,20)
	fmt.Println(c)
}
//go中不支持函数的重载
//go中函数也是一种数据类型，可以赋值给一个变量，通过变量可以调用函数
//go中函数可以作为形参，并且调用
/*go中支持自定义数据类型名
语法：type 自定义数据类型名 数据类型 //相当于起一个别名 eg:type myint int





*/