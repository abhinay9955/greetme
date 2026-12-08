package main

import "math/rand/v2"

var GREETINGS []string = []string{"Have a nice day!!", "Have a great day ahead!!"}

func Greet() string {
	idx := rand.IntN(2)
	return GREETINGS[idx]
}

func main() {

}
