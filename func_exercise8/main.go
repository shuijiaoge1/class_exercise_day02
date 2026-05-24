
package main

import "fmt"

func main() {
	// 1. 输出小写 a-z
	fmt.Println("小写 a-z:")
	for i := 'a'; i <= 'z'; i++ {
		fmt.Printf("%c ", i)
	}
	fmt.Println() // 换行

	// 2. 输出大写 Z-A (倒序)
	fmt.Println("大写 Z-A:")
	for i := 'Z'; i >= 'A'; i-- {
		fmt.Printf("%c ", i)
	}
	fmt.Println() // 换行
}