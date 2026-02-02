package main

import (
  "fmt"
  "strings"
)

// Custom type based on float64
type Celsius float64
type Fahrenheit float64

func (c Celsius) ToFahrenheit() Fahrenheit {
  return Fahrenheit(c*9/5 + 32)
}

func (f Fahrenheit) ToCelsius() Celsius {
  return Celsius((f - 32) * 5 / 9)
}

func (c Celsius) String() string {
  return fmt.Sprintf("%.1f C", c)
}

// Custom type based on string
type MyString string

func (s MyString) Shout() string {
  return strings.ToUpper(string(s)) + "!"
}

// Custom type based on slice
type IntSlice []int

func (s IntSlice) Sum() int {
  total := 0
  for _, v := range s {
    total += v
  }
  return total
}

func main() {
  fmt.Println("=== Methods on Custom Types ===")

  temp := Celsius(25)
  fmt.Println("Temperature:", temp)
  fmt.Println("In Fahrenheit:", temp.ToFahrenheit())

  tempF := Fahrenheit(98.6)
  fmt.Println("\nBody temp:", tempF)
  fmt.Println("In Celsius:", tempF.ToCelsius())

  fmt.Println("\n=== String Methods ===")
  greeting := MyString("hello world")
  fmt.Println("Original:", greeting)
  fmt.Println("Shouted:", greeting.Shout())

  fmt.Println("\n=== Slice Methods ===")
  numbers := IntSlice{1, 2, 3, 4, 5}
  fmt.Println("Numbers:", numbers)
  fmt.Println("Sum:", numbers.Sum())
}
