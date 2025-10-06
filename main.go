package main

import "fmt"

func main() {
	const USDinEUR float64 = 0.85
	const USDinRUB float64 = 83.11
	var EUR float64 = USDinRUB / USDinEUR
	fmt.Print(EUR)
}
