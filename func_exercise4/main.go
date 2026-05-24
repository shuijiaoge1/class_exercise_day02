package main
import ("fmt"
"math/rand"
"time"
)
func guessnumber(){
	fmt.Println("请输入数字,10次机会：")
	rand.Seed(time.Now().UnixNano())
	num:=rand.Intn(100)+1
	for i:=1;i<=10;i++{
	fmt.Println("请输入数字：")
	var n int
	fmt.Scanln(&n)
	if n==num{
	if i==1{
	fmt.Println("你真是个天才")
	break}else if (i==2||i==3){
	fmt.Println("你很聪明")
	break}else if (i>=4&&i<=9){
	fmt.Println("一般般")
	break}else if i==10{
	fmt.Println("你太菜了")
	break
}}
	if i==10{
	fmt.Println("你输入的数字不对")
}
	}
}
func main() { 
	guessnumber()
}