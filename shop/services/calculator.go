package services

import (
	"shop/models"
)

func TotalPrice(products []models.Product) float64{
	sum := 0.0
	for _, v := range products{
		sum += v.Price
	}
	return sum
}

func MostExpensive(products []models.Product) models.Product{
	var product models.Product
	max := 0.0
	for k, v := range products{
		if v.Price > max{
			max = v.Price
			product = products[k]
		}
	}
	return product
}