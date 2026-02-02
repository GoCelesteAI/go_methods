package main

import "fmt"

// Rectangle struct
type Rectangle struct {
  Width  float64
  Height float64
}

// Method with value receiver
// The receiver (r Rectangle) comes before the method name
func (r Rectangle) Area() float64 {
  return r.Width * r.Height
}

// Another method
func (r Rectangle) Perimeter() float64 {
  return 2 * (r.Width + r.Height)
}

func (r Rectangle) Describe() string {
  return fmt.Sprintf("Rectangle: %.1f x %.1f", r.Width, r.Height)
}

func main() {
  fmt.Println("=== Method Basics ===")

  rect := Rectangle{Width: 10, Height: 5}

  // Call methods using dot notation
  fmt.Println(rect.Describe())
  fmt.Printf("Area: %.1f\n", rect.Area())
  fmt.Printf("Perimeter: %.1f\n", rect.Perimeter())

  fmt.Println("\n=== Another Rectangle ===")
  rect2 := Rectangle{Width: 3, Height: 4}
  fmt.Println(rect2.Describe())
  fmt.Printf("Area: %.1f\n", rect2.Area())
}
