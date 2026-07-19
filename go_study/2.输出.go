package main

import "fmt"

func main() {
	//换行进行输出
	fmt.Println("hello", "你好")
	fmt.Printf("%s 你真帅 \n", "Kilsme")
	fmt.Printf("%s 你真帅", "Kilsme")
	//整数占位符
	fmt.Printf("%d\n", 3)
	//小数
	fmt.Printf("%f\n", 3.102929023)
	//保留三位小数 四舍五入
	fmt.Printf("%.3f\n", 3.102929023)
	//显示打印类型
	fmt.Printf("%T %T\n", "你好", 2.5)
	fmt.Printf("%v \n", "你好")
	fmt.Printf("%v\n", "")
	//进行打印空字符串
	fmt.Printf("%#v\n", "")
	var f = fmt.Sprintf("%.2f", 3.237)
	fmt.Printf(f)

}
