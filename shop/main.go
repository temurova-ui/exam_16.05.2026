package main

import (
	"fmt"
	"shop/services"
	"shop/storage"
)

func main()  {
	fmt.Println(services.MostExpensive(storage.SeedProducts()))
	fmt.Println(services.TotalPrice(storage.SeedProducts()))
}