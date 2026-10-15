package main

import "fmt"

func main() {
	var m1 map[string]int
	m2 := map[string]int{}
	m3 := map[string]int{
		"Alice": 100,
		"Bob":   200,
	}
	m4 := make(map[string]int)

	m4["Charlie"] = 300
	m4["Alice"] = 150

	value := m4["Alice"]
	fmt.Println("Alice:", value)

	value, exists := m4["David"]
	if exists {
		fmt.Println("David:", value)
	} else {
		fmt.Println("David 不存在")
	}
	delete(m3, "Alice")

	//for key, value := range m4 {
	//	fmt.Printf("%s: %d\n", key, value)
	//}
	for key, value := range m4 {
		fmt.Println("key:", key, "value:", value)
	}

	fmt.Println("Map 长度:", len(m4), m1, m2)
}
