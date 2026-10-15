package main

import "fmt"

type User struct {
	ID   int
	Name string
}

func main() {
	users1 := []User{
		{ID: 1, Name: "Alice"},
		{ID: 2, Name: "Bob"},
	}

	users1[0].Name = "Alice Updated"
	fmt.Println(users1[0].Name)

	users2 := []*User{
		{ID: 1, Name: "Alice"},
		{ID: 2, Name: "Bob"},
	}

	users2[0].Name = "Alice Updated"
	fmt.Println(users2[0].Name) // Alice Updated
}
