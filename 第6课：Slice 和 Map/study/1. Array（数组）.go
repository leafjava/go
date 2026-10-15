package main

import "fmt"

func main() {
	var arr1 [5]int
	arr1[0] = 10
	arr1[1] = 20

	arr2 := [3]string{"Alice", "Bob", "Charlie"}

	arr3 := [...]int{1, 2, 3, 4, 5}

	fmt.Println(arr1, arr2, arr3)
	fmt.Println("长度", len(arr3))
}
