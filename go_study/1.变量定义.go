package main

import (
	version "Golang-study/go_study/version"
	"fmt"
)

func hello() {
	fmt.Println("hello world")
	fmt.Println(age)
}

var (
	s1 string = "hello"
	s2        = "world"
	//使用大括号的形式进行赋值
)

const version2 string = "2.0.1" //进行命名常量的时候必须定义同时赋值
var age int8 = 18               //定义全局变量
var age1 = 19

// 在函数外定义全局变量要用var关键字进行命名的
// 全局变量不使用编译可以通过
func main() {
	//先声明
	var name string
	//在进行赋值
	name = "Kilsme"
	fmt.Println(name)
	//声明并且赋值
	var name1 string = "Kilsme"
	fmt.Println(name1)
	//进行省略类型
	var name2 = "Kilsme"
	fmt.Println(name2)
	//声明并且进行赋值  短声明符号
	name3 := "Kilsme"
	fmt.Println(name3)
	//进行调用函数
	hello()

	//一次进行命名
	var a1, a2 = 1, 2
	fmt.Println(a1, a2)

	fmt.Println(version.Version)
	version.Hello()
}
