package main

import (
	"fmt"
	"sort"
)

func main() {
	/*
		数组 arr数组内的元素必须全部一致
		数组里的元素必须全部为同一类型，要嘛全部是字符串，要嘛全部是整数
		声明数组时，必须指定其长度或者大小
	*/
	var arrsus []int
	fmt.Printf("%T\n", arrsus)
	var array [3]int = [3]int{1, 2, 3}
	fmt.Println(array)
	var array1 = [3]int{1, 2, 3}
	fmt.Println(array1)
	var array2 = [...]int{1, 2, 3}
	fmt.Println(array2)
	//进行修改某个值 根据索引
	array1[0] = 100
	fmt.Println(array1)
	var sList = [...]string{"a", "b", "c", "d"}
	fmt.Println(sList)
	//拿到倒数第三的元素
	fmt.Println(sList[len(sList)-3])

	//切片  slice相较于数组比较灵活，声明切片后长度是可以进行变化的
	//定义切片
	var arrlist []string
	arrlist = append(arrlist, "aaa")
	arrlist = append(arrlist, "你hao")
	fmt.Println(arrlist)
	fmt.Println(len(arrlist))
	//进行修改第二个元素
	arrlist[1] = "三角洲牛逼"
	fmt.Println(arrlist)

	//make函数 除了基本数据类型，其他类型如果之定义不赋值，那么实际的值就是nil
	//定义字符串切片
	var list []string
	fmt.Println(list == nil) //true
	//通过make函数创建知道长度，指定容量的切片了
	//make([]type, length, capacity)
	var list2 = make([]string, 0)
	fmt.Println("--------")
	list2 = append(list2, "aaa")
	fmt.Println(list2, len(list2), cap(list2))
	fmt.Println(list2 == nil) //false
	list3 := make([]int, 2, 2)
	fmt.Println(list3, len(list3), cap(list3))

	var tempList = [...]string{"a", "b", "c", "d"}
	slices := tempList[:]
	fmt.Println(slices)
	fmt.Println(tempList[1:2]) //左闭右开区间

	//进行切片排序
	var tempList2 = []int{5, 4, 3, 2, 7}
	fmt.Println("排序前", tempList2)
	sort.Ints(tempList2)
	fmt.Println("进行升序", tempList2)
	sort.Sort(sort.Reverse(sort.IntSlice(tempList2)))
	fmt.Println("降序", tempList2)

	/*
		Map map中key必须是基本数据类型，value可以是任意类型
		但是map进行使用前要进行初始化
	*/
	// 声明
	var m1 map[string]string
	// 初始化1
	m1 = make(map[string]string)
	// 初始化2
	m1 = map[string]string{}
	// 设置值
	m1["name"] = "枫枫"
	fmt.Println(m1)
	// 取值
	fmt.Println(m1["name"])
	// 删除值
	delete(m1, "name") //参数名，key
	fmt.Println(m1)
	//也可以声明并赋值
	// 声明并赋值
	//var m4 = map[string]string{}
	//var m5 = make(map[string]string)
	/*
	   如果只有一个参数接，那这个参数就是值，如果没有，这个值就是类型的零值
	   如果两个参数接，那第二个参数就是布尔值，表示是否有这个元素
	*/
	var tempMap2 = make(map[int]int)
	tempMap2[19] = 1
	fmt.Println(tempMap2)
	var tempMap = map[string]int{
		"age": 21,
	}
	age1 := tempMap["age1"]
	fmt.Println(age1)
	age2, ok := tempMap["age1"]
	fmt.Println(age2, ok)
}
