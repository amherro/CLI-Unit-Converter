package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

type model struct {
	choices  []string
	cursor   int
	selected map[int]struct{}
}

func initialModel() model {
	return model{
		choices:  []string{"1.) Temperature", "2.) Distance", "3.) Weight"},
		selected: make(map[int]struct{}),
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.choices)-1 {
				m.cursor++
			}
		case "enter", "space":
			_, ok := m.selected[m.cursor]
			if ok {
				delete(m.selected, m.cursor)
			} else {
				m.selected[m.cursor] = struct{}{}
			}
		}
	}
	return m, nil
}

func (m model) View() string {
	text1 := "Welcome to the CLI Unit Converter\n"
	text2 := "Please select a conversion category: \n"

	for i, choice := range m.choices {
		cursor := " "
		if m.cursor == i {
			cursor = ">"
		}

		checked := ""
		if _, ok := m.selected[i]; ok {
			checked = "x"
		}

		text2 += fmt.Sprintf("%s [%s] %s\n", cursor, checked, choice)
	}
	text2 += "\nPress q to quit.\n"
	return text1 + text2
}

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
		fmt.Println("Please input a temperature in Celsius: ")
		result, err := getNumberToConvert()

		if err != nil {
			fmt.Println("Please input a valid number: ")
			return convertUnit(unit)
		}

		temp := CelsiusToFahrenheit{result}
		return temp.Convert(), "degrees Fahrenheit"

	case "fahrenheit":
		fmt.Println("Please input a temperature in Fahrenheit: ")
		result, err := getNumberToConvert()

		if err != nil {
			fmt.Println("Please input a valid number: ")
			return convertUnit(unit)
		}

		temp := FahrenheitToCelsius{result}
		return temp.Convert(), "degrees Celsius"

	case "miles":
		fmt.Println("Please input a distance in miles: ")
		result, err := getNumberToConvert()

		if err != nil {
			fmt.Println("Please input a valid number: ")
			return convertUnit(unit)
		}

		dist := MilesToKilometers{result}
		return dist.Convert(), "kilometers"

	case "kilometers":
		fmt.Println("Please input a distance in kilometers: ")
		result, err := getNumberToConvert()
		if err != nil {
			fmt.Println("Please input a valid number: ")
			return convertUnit(unit)
		}

		dist := KilometersToMiles{result}
		return dist.Convert(), "miles"
	case "pounds":
		fmt.Println("Please input a weight in pounds: ")
		result, err := getNumberToConvert()

		if err != nil {
			fmt.Println("Please input a valid number: ")
			return convertUnit(unit)
		}

		weight := PoundsToKilograms{result}
		return weight.Convert(), "kilograms"

	case "kilograms":
		fmt.Println("Please input a weight in pounds: ")
		result, err := getNumberToConvert()

		if err != nil {
			fmt.Println("Please input a valid number: ")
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
	p := tea.NewProgram(initialModel())

	if _, err := p.Run(); err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
	}

	// fmt.Println("Welcome to the CLI Unit Converter")
	// fmt.Println("Please select a conversion category: ")
	// fmt.Print(" 1.) Temperature\n 2.) Distance\n 3.) Weight\n")
	// // Select a category
	// category := categorySelect()
	// // Select a unit
	// unit := unitSelect(category)

	// // Run conversion
	// result, convertedUnit := convertUnit(unit)
	// fmt.Println(result, convertedUnit)
}
