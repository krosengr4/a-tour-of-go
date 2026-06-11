package main

// Every Go program is made up of packages.
// Programs start running in the main package.
// This package is using packages with import paths "fmt" and "math/rand"

import (
	"fmt"
	"math/rand"
	"packages/exported"
)

func main() {
	fmt.Println("My name is kevin and my favorite number is", rand.Intn(10))

	exported.Introduce()
}
