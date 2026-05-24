package main
import "fmt"
//打印金字塔封装为函数
func print_ta(height int){
	for i:=1;i<=height;i++{
		for k:=1;k<=height-i;k++{
			fmt.Print(" ")
		}
		for j:=1;j<=2*i-1;j++{
			fmt.Print("*")
		}
		fmt.Println()
	}
}
//打印九九乘法表封装为函数
func print_biao(height int){
	for i:=1;i<=height;i++{
		for j:=1;j<=i;j++{
			fmt.Printf("%v*%v=%v\t",j,i,j*i)
		}
		fmt.Println()
	}
}
func main() {
  print_ta(5)
  fmt.Println("----------------------------")
  print_biao(9)
}