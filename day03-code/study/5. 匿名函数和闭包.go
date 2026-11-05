package main

import "fmt"

//func main() {
//	//add := func(a, b int) int {
//	//	return a + b
//	//}
//	//
//	//result := add(10, 20)
//	//fmt.Println("结果:", result)
//	//
//	//func(name string) {
//	//	fmt.Println("Hello,", name)
//	//}("leaf")
//
//	//add := func(a, b int) int {
//	//	return a + b
//	//}
//	//
//	//fmt.Println(add(1, 2))
//	//
//	//func(name string) {
//	//	fmt.Println(name)
//	//}("leaf")
//
//}

func counter() func() int {
	count := 0
	return func() int {
		count++
		return count
	}
}

func createTxCounter(initialCount int) func(txHash string) int {
	count := initialCount

	return func(txHash string) int {
		count++
		fmt.Printf("处理交易 #%d: %s\n", count, txHash)
		return count
	}
}

func main() {
	c1 := counter()
	fmt.Println(c1()) // 1
	fmt.Println(c1()) // 2
	fmt.Println(c1()) // 3

	c2 := counter()
	fmt.Println(c2()) // 1（独立的计数器）

	txCounter := createTxCounter(0)
	txCounter("0xabc123")
	txCounter("0xdef456")
	txCounter("0xghi789")
}
