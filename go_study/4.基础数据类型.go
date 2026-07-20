package main

import (
	"fmt"
	"math"
)

func main() {
	//go的基础数据类型:整数，浮点，复数，布尔，字符串类型
	/*
					var n1 uint8 = 2
					var n2 uint16 = 2
					var n3 uint32 = 2
					var n4 uint64 = 2
					var n5 uint = 2
					var n6 int8 = 2
					var n7 int16 = 2
					var n8 int32 = 2
					var n9 int64 = 2
					var n10 int = 2
				默认的数字定义类型是int类型
				带个u就是无符号，只能存正整数
				后面的数字就是2进制的位数
				uint8还有一个别名 byte， 一个字节=8个bit位
				int类型的大小取决于所使用的平台
			uint8也急速hi8个二进制 最小0 最大就是2的八次方-1
		那int8，因为要拿一位存符合，
		使用实际只有七位可用，所以最小的
		就是负2的七次方=-128，
		最大的就是2的七次方-1=127
	*/
	fmt.Printf("%0.f\n", math.Pow(2, 64))
	var n1 int = 9223372036854775807
	fmt.Println(n1)
	//var n2 int = 9223372036854775808 // 看它报不报错

	/*
		浮点型
		Go语言支持两种浮点型数：float32 和 float64
		float32 的浮点数的最大范围约为3.4e38，可以使用常量定义：math.MaxFloat32
		float64 的浮点数的最大范围约为 1.8e308，可以使用一个常量定义：math.MaxFloat64
		如果没有显式声明，则默认是float64
	*/

	/*
		字符型
		byte rune
	*/
	var c1 = 'a'
	var c2 = 97
	fmt.Println(c1)
	fmt.Println(c2)
	//直接进行打印都是数字

	fmt.Printf("%c %c\n", c1, c2) //以字符的形式进行打印
	var r1 rune = '中'
	fmt.Printf("%c\n", r1)
	/*
		在 Go 中，字符的本质是一个整数，直接输出时，是该字符对应的 UTF-8 编码的码值
		可以直接给某个变量赋一个数字，然后按格式化输出时 %c ，会输出该数字对应的 unicode 字符
		字符类型是可以进行运算的，相当于一个整数，因为它都对应有 Unicode 码。
	*/
	/*
		字符串类型  字符串赋值使用的双引号
	*/
	var s string = "ki"
	fmt.Printf(s)
	//常见的转移字符
	fmt.Println("pp\t知道")              // 制表符
	fmt.Println("pp\n知道")              // 回车
	fmt.Println("\"pp\"知道")            // 双引号
	fmt.Println("pp\r知道")              // 回到行首
	fmt.Println("C:\\pprof\\main.exe") // 反斜杠
	//多行字符串进行打印
	var s1 = `hello 你好
		world
        你好
`
	fmt.Println(s1)
	//布尔类型  true false
	/*
		布尔类型变量的默认值为false
		Go 语言中不允许将整型强制转换为布尔型
		布尔型无法参与数值运算，也无法与其他类型进行转换
	*/
	/*
		零值问题 不复制默认的数值
		如果我们给一个基本数据类型只声明不赋值
		那么这个变量的值就是对应类型的零值，例如int就是0，bool就是false，字符串就是""
	*/
}
