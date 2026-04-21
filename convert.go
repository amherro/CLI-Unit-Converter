package main

import "math"

type Converter interface {
	Convert() float64
}

type CelsiusToFahrenheit struct {
	name string
	Temp float64
}

func (c CelsiusToFahrenheit) Convert() float64 {
	return math.Round((c.Temp * 1.8) + 32)
}

type FahrenheitToCelsius struct {
	name string
	Temp float64
}

func (f FahrenheitToCelsius) Convert() float64 {
	return math.Round((f.Temp - 32) / 1.8)
}

type MilesToKilometers struct {
	name     string
	Distance float64
}

func (m MilesToKilometers) Convert() float64 {
	return math.Round(m.Distance * 1.609344)
}

type KilometersToMiles struct {
	name     string
	Distance float64
}

func (k KilometersToMiles) Convert() float64 {
	return math.Round(k.Distance / 1.609344)
}

type PoundsToKilograms struct {
	name   string
	Weight float64
}

func (p PoundsToKilograms) Convert() float64 {
	return math.Round(p.Weight / 2.2046)
}

type KilogramsToPounds struct {
	name   string
	Weight float64
}

func (k KilogramsToPounds) Convert() float64 {
	return math.Round(k.Weight * 2.2046)
}
