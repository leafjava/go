package main

func (w *Wallet) Deposit(amount float64) {
	w.Balance += amount
}

type LargeStruct struct {
	Data [1000000]int
}
