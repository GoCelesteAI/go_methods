package main

import "fmt"

type Counter struct {
  Value int
  Name  string
}

// Value receiver - gets a COPY, cannot modify original
func (c Counter) Display() {
  fmt.Printf("%s: %d\n", c.Name, c.Value)
}

// Value receiver - this WON'T work as expected!
func (c Counter) IncrementWrong() {
  c.Value++ // Only modifies the copy
}

// Pointer receiver - can modify the original
func (c *Counter) Increment() {
  c.Value++
}

func (c *Counter) Add(amount int) {
  c.Value += amount
}

func (c *Counter) Reset() {
  c.Value = 0
}

func main() {
  fmt.Println("=== Pointer Receivers ===")

  counter := Counter{Name: "MyCounter", Value: 0}
  counter.Display()

  fmt.Println("\nUsing value receiver (wrong):")
  counter.IncrementWrong()
  counter.IncrementWrong()
  counter.IncrementWrong()
  counter.Display() // Still 0!

  fmt.Println("\nUsing pointer receiver (correct):")
  counter.Increment()
  counter.Increment()
  counter.Increment()
  counter.Display() // Now 3!

  fmt.Println("\nAdding 10:")
  counter.Add(10)
  counter.Display()

  fmt.Println("\nResetting:")
  counter.Reset()
  counter.Display()
}
