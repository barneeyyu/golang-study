package main

import "fmt"

func main() { // 一個package只能有一個main函式
	var MyName int // 變數宣告（必須使用，不然會報錯）
	fmt.Println(MyName)
	var a int = 8
	var b = a // 自動推斷b的類型
	_ = b     // "_"為障礙符，不使用的意思
	c := b    // ":"為宣告，等同於var
	a = c     // 前面宣告過了，就不用加":"或"var"

	var (
		d uint16
		e int8
		f float32
		g float64
	)
	d = 05        // 前綴0表示八進位
	a = 0o57      // 前綴0o一樣表示八進位，所以後面數字只要超過7，就會報錯
	a = 0xabc     // 前綴0x一樣表示十六進位
	a = 5_0_123_7 // 加底線可以無視，只是方便表示（像是錢每隔三位會逗號，ex: 1,000,000）
	f = 1.432
	g = 34.    // 輸出為34.000000（默認輸出6位小數）
	m := 34.   // float64
	var n bool // 默認為false

	_, _, _, _ = d, e, f, m

	fmt.Printf("a=%d, g=%.2f, n=%t\n", a, g, n)
	fmt.Printf("f=%g, f=%e\n", f, f)
}
