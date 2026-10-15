package main

import "fmt"

type Wallet struct {
	Address  string  `json:"address"`
	Balance  float64 `json:"balance"`
	Network  string  `json:"network,omitempty"`
	Internal string  `json:"-"`
}

func main() {
	w := Wallet{
		Address:  "0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb",
		Balance:  1.5,
		Network:  "Ethereum",
		Internal: "my-secret-key",
	}

	fmt.Printf("%+v\n", w)
}
