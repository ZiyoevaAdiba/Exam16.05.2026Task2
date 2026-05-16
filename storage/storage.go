package storage

import (
	"math/rand"
	"shop/models"
	"strconv"
)

func SeedProducts() []models.Product {
	var products []models.Product
	for i := 0; i < 6; i++ {
		product := models.Product{
			ID:       i + 1,
			Name:     "Product" + strconv.Itoa(i+1),
			Price:    float64(rand.Intn(1000)),
			Quantity: rand.Intn(10),
		}
		products = append(products, product)
	}
	return products
}
