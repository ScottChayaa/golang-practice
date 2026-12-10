package main

import "fmt"

func main() {
	var student2 = "Jane" // 推斷: string
	str1 := `IronMan,  
his name is Tony Stark,
and he is my favorite hero.` // 簡寫推斷: 多行 string
	x := 2 // 簡寫推斷: int
	x = 3

	const pi = 3.14 // 常數

	sum := 1
	for sum < 1000 {
		sum += sum
	}
	fmt.Println(sum)

	fmt.Println(str1)
	fmt.Println(student2)
	fmt.Println(x)
}
