package main

import (
	"fmt"
	"time"
)

func main() {
	start := time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC)

	var year, month, day int
	fmt.Print("请输入日期（格式: 年 月 日，如 2024 5 12）: ")
	fmt.Scan(&year, &month, &day)

	input := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
	diff := int(input.Sub(start).Hours() / 24)

	if diff < 0 {
		fmt.Println("日期不能早于1990-01-01！")
		return
	}

	remainder := diff % 5
	if remainder < 3 {
		fmt.Printf("%d-%d-%d 这天在打鱼\n", year, month, day)
	} else {
		fmt.Printf("%d-%d-%d 这天在晒网\n", year, month, day)
	}
}
