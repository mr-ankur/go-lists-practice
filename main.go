package main

import "fmt"

type Product struct {
	id    string
	title string
	price float64
}

func main() {
	products := []Product{{id: "1", title: "Shirt", price: 399.0}, {id: "2", title: "Hat", price: 199.0}}

	fmt.Println(products[0].title, products[1].title)

	products = append(products, Product{"3", "Watch", 99.0})

	fmt.Println(products[0].title, products[1].title, products[2].title)
	fmt.Println(products)
}

// func main() {
// 	hobbies := []string{"Cricket", "Music"}

// 	fmt.Println(hobbies)

// 	hobbies[1] = "Travelling"

// 	fmt.Println(hobbies)

// 	hobbies = append(hobbies, "Music")

// 	fmt.Println(hobbies)
// }

// func main() {
// 	hobbies := [3]string{"Cricket", "Music", "Travelling"}

// 	fmt.Println(hobbies)

// 	fmt.Println(hobbies[0])

// 	fmt.Println(hobbies[1:3])

// 	featuredHobbies := hobbies[:2]
// 	// highlightedHobbies := hobbies[0:2]

// 	fmt.Println(featuredHobbies)
// 	// fmt.Println(highlightedHobbies)

// 	highlightedHobbies := featuredHobbies[1:3]
// 	fmt.Println(highlightedHobbies)
// }
