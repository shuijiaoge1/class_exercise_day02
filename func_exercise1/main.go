package main
import "fmt"
//匿名函数的使用
//3.全局匿名函数的使用
var flag2=func(a,b int)int{
	return a*b
}
func main(){
	//1.直接定义时调用，这种方法只能调用一次(最经常使用的方式)
	res1:=func (a,b int)int{
		return a+b
	}(10,20)
	fmt.Println(res1)
	fmt.Println("---------------------------")
	//2.赋值给变量从而通过变量调用
	flag:=func (a,b int)int{
		return a-b
	}
	res2:=flag(30,20)
	fmt.Println("30-20的结果是",res2)
	fmt.Println("---------------------------")
	res3:=flag2(2,3)
	fmt.Println(res3)

}