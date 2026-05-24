package main
import "fmt"
//内置函数(不需要通过 import 引入)
func main() { 
	//len() 函数
	str:="hello world"
	fmt.Println(len(str))//按字节来统计字符串长度
	str1:="你好,世界"
	fmt.Println(len(str1))//UTF-8编码:一个汉字三字节
	fmt.Println("--------------------------")
	//new() 函数,用来分配内存，主要用来分配值类型，如int,float,struct,返回的是指针
	num1:=new(int)
	fmt.Printf("num1地址：%v,num1值：%v\n",&num1,num1)
	fmt.Printf("%v",*num1)
}
