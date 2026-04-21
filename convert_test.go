package main

import (
	"testing"
)

func TestConvert(t *testing.T) {
	t.Run("Celcius to Fahrenheit", func(t *testing.T) {
		temp := CelsiusToFahrenheit{26}
		got := temp.Convert()
		want := 79.0

		if got != want {
			t.Errorf("Error: got %.1f want %.1f", got, want)
		}

	})
	t.Run("Fahrenheit to Celcius", func(t *testing.T) {
		temp := FahrenheitToCelsius{91}
		got := temp.Convert()
		want := 33.0
		if got != want {
			t.Errorf("Error: got %.1f want %.1f", got, want)
		}
	})
	t.Run("Miles to Kilometers", func(t *testing.T) {
		miles := MilesToKilometers{17.0}
		got := miles.Convert()
		want := 27.0

		if got != want {
			t.Errorf("Error: got %.1f want %.1f", got, want)
		}
	})
	t.Run("Kilometers to Miles", func(t *testing.T) {
		kilometers := KilometersToMiles{17.0}
		got := kilometers.Convert()
		want := 11.0

		if got != want {
			t.Errorf("Error: got %.1f want %.1f", got, want)
		}
	})
	t.Run("Pounds to Kilograms", func(t *testing.T) {
		weight := PoundsToKilograms{100.0}
		got := weight.Convert()
		want := 45.0

		if got != want {
			t.Errorf("Error: got %.1f want %.1f", got, want)
		}
	})
	t.Run("Kilograms to Pounds", func(t *testing.T) {
		kilograms := KilogramsToPounds{100.0}
		got := kilograms.Convert()
		want := 220.0

		if got != want {
			t.Errorf("Error: got %.1f want %.1f", got, want)
		}
	})
}
