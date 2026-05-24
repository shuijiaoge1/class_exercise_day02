package main
import ("fmt"
"time"
)
func main() {
now:=time.Now()
fmt.Println(now)
fmt.Println(now.Year())
fmt.Println(int(now.Month()))
fmt.Println(now.Day())
fmt.Println(now.Hour())
fmt.Println(now.Minute())
fmt.Println(now.Second())
test()
}
func test()(){
	for i:=1;i<=100;i++{
		fmt.Println(i)
		time.Sleep(time.Millisecond*100)
		if i==100{
			break
		}
	}
}//时间常量的演示,time中sleep函数的使用
