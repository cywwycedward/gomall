package main

type Product struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Price int    `json:"price"`
	Stock int    `json:"stock"`
}

var products = map[int]Product{
	1: {
		ID:    1,
		Name:  "Keyboard",
		Price: 29900,
		Stock: 10,
	},
	2: {
		ID:    2,
		Name:  "Mouse",
		Price: 9900,
		Stock: 20,
	},
}
