package main

import "fmt"

// 變數宣告與推斷
func P1Variable() {
	str1 := `IronMan,
his name is Tony Stark,
and he is my favorite hero.` // 簡寫推斷: 多行 string
	var student2 = "Jane" // 推斷: string
	x := 2                // 簡寫推斷: int
	fmt.Println(x)
	x = 3
	const pi = 3.14 // 常數

	fmt.Println(str1)
	fmt.Println(student2)
	fmt.Println(x)
	x += 23
	fmt.Println(x)
	fmt.Println(pi)
	fmt.Println("---")
}
