package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func inputReader() string {
	reader := bufio.NewReader(os.Stdin)
	input, _ := reader.ReadString('\n')
	return strings.ToLower(input)
}

func categorySelect() string {
	category := inputReader()

	if (category != "temperature\n") && (category != "distance\n") && (category != "weight\n") {
		fmt.Println("Please select a valid option")
		category = categorySelect()
	} else {
		return strings.ToLower(category)
	}
	return strings.ToLower(category)
}

func selectTempUnits() string {
	fmt.Println("Which units would you like to convert?")
	fmt.Print(" 1.) Celsius to Fahrenheit\n 2.) Fahrenheit to Celsius\n")

	unit := inputReader()
	return unit
}

func selectDistanceUnits() string {
	fmt.Println("Which units would you like to convert?")
	fmt.Print(" 1.) Miles to Kilometers\n 2.) Kilometers to Miles\n")

	unit := inputReader()
	return unit
}
func selectWeightUnits() string {
	fmt.Println("Which units would you like to convert?")
	fmt.Print(" 1.) Pounds to Kilograms\n 2.) Kilograms to Pounds\n")

	unit := inputReader()
	return unit
}

func unitSelect(category string) string {
	switch category {
	case "temperature\n":
		unit := selectTempUnits()
		return unit
	case "distance\n":
		unit := selectDistanceUnits()
		return unit
	case "weight\n":
		unit := selectWeightUnits()
		return unit
	default:
		return "Does not exist"
	}
}

// func convertUnits(unit string) (float64, error) {
// 	switch unit {
// 	case "celsius":
// 		pounds := CelsiusToFahrenheit{}
// 		return pounds.Convert(), nil
// 	default:
// 		// ******* Want to return the value and error. Error will be nil if conversion is successful but will be thrown if not. Will probably have to update the structs/methods to return an error *******
// 		return 0, error
// 	}
// }

func main() {
	fmt.Println("Welcome to the CLI Unit Converter")
	fmt.Println("Please select a conversion category: ")
	fmt.Print(" 1.) Temperature\n 2.) Distance\n 3.) Weight\n")
	// Select a category
	category := categorySelect()
	// Select a unit
	unit := unitSelect(category)

	fmt.Println(unit)
	// Run conversion
	// convertUnits(unit)
}
