package main
import "fmt"
func main() {
	// 定义操作数，可以在循环外定义，也可以在循环内根据需求重新输入
	var a, b int
	a = 10
	b = 5

	for {
		fmt.Println("------------------小小计算器------------------")
		fmt.Println("1.加法")
		fmt.Println("2.减法")
		fmt.Println("3.乘法")
		fmt.Println("4.除法")
		fmt.Println("0.退出")
		fmt.Print("请选择：") // 使用 Print 而不是 Println，让输入在同一行更美观

		var choice int
		// 读取用户输入
		if _, err := fmt.Scanln(&choice); err != nil {
			fmt.Println("输入无效，请输入数字")
			continue // 跳过本次循环，重新开始
		}

		// switch 必须在 for 循环内部，这样才能访问到 choice
		switch choice {
		case 1:
			fmt.Printf("%d+%d=%d\n", a, b, a+b)
		case 2:
			fmt.Printf("%d-%d=%d\n", a, b, a-b)
		case 3:
			fmt.Printf("%d*%d=%d\n", a, b, a*b)
		case 4:
			if b == 0 {
				fmt.Println("错误：除数不能为0")
			} else {
				fmt.Printf("%d/%d=%d\n", a, b, a/b)
			}
		case 0:
			fmt.Println("欢迎下次再来")
			return // 直接退出 main 函数，结束程序
		default:
			fmt.Println("输入错误，请重新输入")
		}
		
		// 可选：每次计算后暂停一下，或者清屏，提升体验
		// fmt.Println("按回车继续...")
		// fmt.Scanln()
	}
}