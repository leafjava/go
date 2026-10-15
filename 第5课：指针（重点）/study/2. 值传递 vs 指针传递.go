package main

import "fmt"

type Wallet struct {
	balance float64
}

func Deposit(w *Wallet, amount float64) {
	w.balance += amount
}

func main() {
	wallet := Wallet{
		balance: 1000,
	}

	Deposit(&wallet, 10)

	fmt.Println(wallet.balance)
}
