package main

import "fmt"

func main() {
	fmt.Print("请你的名字:\n")
	var name string
	fmt.Scan(&name)
	fmt.Print("请你输入age:")
	var age int
	// fmt.Scan 返回两个值：n 和 err
	// n   : 成功扫描并赋值的参数个数（这里最多为 1）
	// err : 扫描过程中发生的错误，输入合法时为 nil
	n, err := fmt.Scan(&age)
	fmt.Println(age, n, err)
}
