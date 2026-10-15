package main

import (
	"encoding/json"
	"fmt"
)

type Wallet struct {
	Address string  `json:"address"`
	Balance float64 `json:"balance"`
	Network string  `json:"network,omitempty"`
	Private string  `json:"-"`
}

func main() {
	w := Wallet{
		Address: "0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb",
		Balance: 1.5,
		Network: "Ethereum",
		Private: "do-not-leak",
	}

	data, err := json.Marshal(w)
	if err != nil {
		panic(err)
	}
	fmt.Println("Marshal:", string(data))

	pretty, _ := json.MarshalIndent(w, "", "  ")
	fmt.Println("MarshalIndent:")
	fmt.Println(string(pretty))
}
