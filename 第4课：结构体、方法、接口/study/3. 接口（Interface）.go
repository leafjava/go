//package main
//
//import "fmt"
//
//func printAnything(v interface{}) {
//	fmt.Printf("类型:%T,值:%v\n", v, v)
//}
//
//func processValue(v interface{}) {
//	switch val := v.(type) {
//	case int:
//		fmt.Println("整数:", val*2)
//	case string:
//		fmt.Println("字符串:", val+" World")
//	default:
//		fmt.Println("未知类型")
//	}
//}
//
//func main() {
//	printAnything(42)
//	printAnything("Hello")
//	printAnything(3.14)
//	printAnything(true)
//
//	fmt.Println("---")
//
//	processValue(100)
//	processValue("Hello")
//	processValue(99.99)
//}

package main

import "fmt"

type PaymentMethod interface {
	Pay(amount float64) error
	GetName() string
}

type EthereumPayment struct {
	WalletAddress string
}

func (e *EthereumPayment) Pay(amount float64) error {
	fmt.Printf("使用以太坊支付 %.2f ETH\n", amount)
	return nil
}

func (e *EthereumPayment) GetName() string {
	return "Ethereum"
}

type TONPayment struct {
	WalletAddress string
}

func (t *TONPayment) Pay(amount float64) error {
	fmt.Printf("使用 TON 支付 %.2f TON\n", amount)
	return nil
}

func (t *TONPayment) GetName() string {
	return "TON"
}

func processPayment(pm PaymentMethod, amount float64) {
	fmt.Printf("支付方式: %s\n", pm.GetName())
	if err := pm.Pay(amount); err != nil {
		fmt.Println("支付失败:", err)
	} else {
		fmt.Println("支付成功!")
	}
}

func main() {
	ethPayment := &EthereumPayment{
		WalletAddress: "0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb",
	}

	tonPayment := &TONPayment{
		WalletAddress: "EQD...",
	}

	processPayment(ethPayment, 1.5)
	fmt.Println("---")
	processPayment(tonPayment, 100)
}
