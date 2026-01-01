package main

import "fmt"

func main() {
	hobbies := []string{"Cricket", "Music"}

	fmt.Println(hobbies)

	hobbies[1] = "Travelling"

	fmt.Println(hobbies)

	hobbies = append(hobbies, "Music")

	fmt.Println(hobbies)
}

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
