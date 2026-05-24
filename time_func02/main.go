package main
import ("fmt"
//time中时间戳的使用，统计函数执行花费的时间
"strconv"
"time"
)
func test(){
	str:=""
	for i:=1;i<=100000;i++{
		str+="hello"+strconv.Itoa(i)
	}
}
func main() {
  start:=time.Now().Unix()
  test()
  end:=time.Now().Unix()
  fmt.Println(end-start)
}