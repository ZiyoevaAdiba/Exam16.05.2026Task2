package services

import "shop/models"

func TotalPrice(products []models.Product) float64 {
	var totalPrice float64
	for _, product := range products {
		totalPrice += product.Price
	}
	return totalPrice
}

func MostExpensive(products []models.Product) models.Product {
	var mostExpensiveProduct models.Product
	var maxPrice float64
	for _, product := range products {
		if product.Price > maxPrice {
			maxPrice = product.Price
			mostExpensiveProduct = product
		}
	}
	return mostExpensiveProduct
}
