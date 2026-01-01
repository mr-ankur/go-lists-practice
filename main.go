package main

import "fmt"

func main() {
	hobbies := [3]string{"Cricket", "Music", "Travelling"}

	fmt.Println(hobbies)

	fmt.Println(hobbies[0])

	featuredHobbies := hobbies[1:3]

	fmt.Println(featuredHobbies)
}
