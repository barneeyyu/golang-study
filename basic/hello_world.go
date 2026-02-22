package main

import "fmt"

func hello_world() { // 蛇形（不推薦）
	fmt.Println("hello world")
}

func HelloWorld() { // 駝峰，首字大寫表示全域可用，小寫表示package內可用
	fmt.Println("hello world")
}

// go語言大多使用駝峰形式，不論方法or變數
