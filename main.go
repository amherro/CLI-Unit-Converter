package main

import (
	"fmt"
	"math"
)

// type Converter interface {
// 	Convert() int
// }

func Convert(degrees float64) float64 {
	return math.Round((degrees * 1.8) + 32)
}

func main() {
	fmt.Println("unit converter")
}
