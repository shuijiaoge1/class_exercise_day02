package main
import "fmt"
//输出100内的素数，每行显示5个，并求和
func isprime() {
	count := 0 // 记录素数的个数，用于控制换行
	sum := 0   // 记录素数的总和
	for i := 2; i <= 100; i++ {
		var j int
		// 判断是否为素数
		for j = 2; j < i; j++ {
			if i%j == 0 {
				break
			}
		}
		// 如果是素数
		if j == i {
			fmt.Printf("%d\t", i) // 打印素数，使用制表符对齐
			sum += i              // 累加求和
			count++               // 计数器加 1
			
			// 每 5 个换一行
			if count%5 == 0 {
				fmt.Println()
			}
		}
	}
	
	// 如果最后一行不足 5 个，确保换行，以免和后面的输出混在一起
	if count%5 != 0 {
		fmt.Println()
	}
	
	fmt.Println("1-100 之间素数的总和为:", sum)
}

func main() {
	isprime()
}