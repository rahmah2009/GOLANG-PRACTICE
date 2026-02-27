package main

// A simple number guessing game in Go using Model
import (
	"fmt"
	"math/rand"
	"time"
)

func main() {
	// Seed random number generator
	rand.Seed(time.Now().UnixNano())

	// Generate random number between 1 and 10
	number := rand.Intn(10) + 1

	var guess int

	fmt.Println("🎮 Welcome to the Guessing Game!")
	fmt.Println("Guess a number between 1 and 10")

	for {
		fmt.Print("Enter your guess: ")
		fmt.Scan(&guess)

		if guess < number {
			fmt.Println("Too low! Try again.")
		} else if guess > number {
			fmt.Println("Too high! Try again.")
		} else {
			fmt.Println("🎉 Correct! You guessed it!🧠")
			break
		}
	}
}
