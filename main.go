package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func inputReader() string {
	reader := bufio.NewReader(os.Stdin)
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)
	input = strings.ToLower(input)

	return input
}

func categorySelect() string {
	category := inputReader()

	if (category != "temperature") && (category != "distance") && (category != "weight") {
		fmt.Println("Please select a valid option")
		category = categorySelect()
	} else {
		return strings.ToLower(category)
	}
	return strings.ToLower(category)
}

func selectTempUnits() string {
	fmt.Println("\nWhich units would you like to convert?")
	fmt.Print(" 1.) Celsius to Fahrenheit\n 2.) Fahrenheit to Celsius\n")

	unit := inputReader()
	return unit
}

func selectDistanceUnits() string {
	fmt.Println("\nWhich units would you like to convert?")
	fmt.Print(" 1.) Miles to Kilometers\n 2.) Kilometers to Miles\n")

	unit := inputReader()
	return unit
}
func selectWeightUnits() string {
	fmt.Println("\nWhich units would you like to convert?")
	fmt.Print(" 1.) Pounds to Kilograms\n 2.) Kilograms to Pounds\n")

	unit := inputReader()
	return unit
}

func unitSelect(category string) string {
	switch category {
	case "temperature":
		unit := selectTempUnits()
		return unit
	case "distance":
		unit := selectDistanceUnits()
		return unit
	case "weight":
		unit := selectWeightUnits()
		return unit
	default:
		return "Does not exist"
	}
}

func getNumberToConvert() (float64, error) {
	input := inputReader()

	inputFloat, err := strconv.ParseFloat(input, 64)

	return inputFloat, err
}

func convertUnit(unit string) (float64, string) {
	switch unit {
	case "celsius":
		fmt.Println("\nPlease input a temperature in Celsius: ")
		result, err := getNumberToConvert()

		if err != nil {
			fmt.Println("\nPlease input a valid number: ")
			return convertUnit(unit)
		}

		temp := CelsiusToFahrenheit{result}
		return temp.Convert(), "degrees Fahrenheit"

	case "fahrenheit":
		fmt.Println("Please input a temperature in Fahrenheit: ")
		result, err := getNumberToConvert()

		if err != nil {
			fmt.Println("\nPlease input a valid number: ")
			return convertUnit(unit)
		}

		temp := FahrenheitToCelsius{result}
		return temp.Convert(), "degrees Celsius"

	case "miles":
		fmt.Println("\nPlease input a distance in miles: ")
		result, err := getNumberToConvert()

		if err != nil {
			fmt.Println("\nPlease input a valid number: ")
			return convertUnit(unit)
		}

		dist := MilesToKilometers{result}
		return dist.Convert(), "kilometers"

	case "kilometers":
		fmt.Println("\nPlease input a distance in kilometers: ")
		result, err := getNumberToConvert()
		if err != nil {
			fmt.Println("Please input a valid number: ")
			return convertUnit(unit)
		}

		dist := KilometersToMiles{result}
		return dist.Convert(), "miles"
	case "pounds":
		fmt.Println("\nPlease input a weight in pounds: ")
		result, err := getNumberToConvert()

		if err != nil {
			fmt.Println("Please input a valid number: ")
			return convertUnit(unit)
		}

		weight := PoundsToKilograms{result}
		return weight.Convert(), "kilograms"

	case "kilograms":
		fmt.Println("\nPlease input a weight in pounds: ")
		result, err := getNumberToConvert()

		if err != nil {
			fmt.Println("\nPlease input a valid number: ")
			return convertUnit(unit)
		}

		weight := KilogramsToPounds{result}
		return weight.Convert(), "lbs"

	default:
		// ******* Want to return the value and error. Error will be nil if conversion is successful but will be thrown if not. Will probably have to update the structs/methods to return an error *******
		// fmt.Println("Please input a valid number.")
		return 0, "There was an error"
	}
}

func main() {
	fmt.Println("Welcome to the CLI Unit Converter")
	fmt.Println("Please select a conversion category: ")
	fmt.Print("\n 1.) Temperature\n 2.) Distance\n 3.) Weight\n")
	// Select a category
	category := categorySelect()
	// Select a unit
	unit := unitSelect(category)

	// Run conversion
	result, convertedUnit := convertUnit(unit)
	fmt.Println(result, convertedUnit)
}
