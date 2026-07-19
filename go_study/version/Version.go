package version

import "fmt"

// 核心思想：首字母大写的变量、函数。方法，属性可在包外进行访问
var Version = "2.0.1"
var kilsme = "1.1"

func Hello() {
	fmt.Println("hello world")
}
