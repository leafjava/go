package main

import "fmt"

//func main() {
//	age := 23
//	fmt.Println("age的值:", age)
//	fmt.Println("age的地址", &age)
//
//	var ptr *int = &age
//	fmt.Println("ptr的值(地址):", ptr)
//	fmt.Println("ptr指向的值:", *ptr)
//
//	*ptr = 24
//
//	fmt.Println("修改后 age 的值:", age)
//
//}

func main() {
	var p1 *int
	var p2 *string
	var p3 *float64

	fmt.Println(p1, p2, p3)

	name := "leaf"
	p2 = &name

	balance := 100.5
	p3 = &balance

	p1 = new(int)
	*p1 = 42

	fmt.Println(*p1, *p2, *p3)

}
