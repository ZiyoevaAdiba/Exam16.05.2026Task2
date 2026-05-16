package main

import (
	"fmt"
	"shop/services"
	"shop/storage"
)

func main() {
	products := storage.SeedProducts()
	fmt.Println("Products:", products)

	totalPrice := services.TotalPrice(products)
	fmt.Println("Total Price:", totalPrice)

	mostExpensive := services.MostExpensive(products)
	fmt.Println("Most Expensive:", mostExpensive)
}
