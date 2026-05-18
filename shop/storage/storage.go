package storage
import (
	"shop/models"
)
func SeedProducts() []models.Product{

	products := []models.Product{
	{
		ID: 1,
		Name: "Phone",
		Price: 1200,
		Quantity: 5,
	},
	{
		ID: 2,
		Name: "Laptop",
		Price: 3500,
		Quantity: 2,
	},
	{
		ID: 3,
		Name: "Mouse",
		Price: 150,
		Quantity: 10,
	},
	{
		ID: 4,
		Name: "Keyboard",
		Price: 300,
		Quantity: 7,
	},
	{
		ID: 5,
		Name: "Monitor",
		Price: 1800,
		Quantity: 3,
	},
}
	return products
}