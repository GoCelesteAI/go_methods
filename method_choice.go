package main

import "fmt"

type Person struct {
  Name string
  Age  int
}

// Value receiver - for reading data
func (p Person) Greet() string {
  return fmt.Sprintf("Hello, I am %s!", p.Name)
}

func (p Person) IsAdult() bool {
  return p.Age >= 18
}

// Pointer receiver - for modifying data
func (p *Person) HaveBirthday() {
  p.Age++
  fmt.Printf("Happy birthday %s! Now %d years old.\n", p.Name, p.Age)
}

func (p *Person) Rename(newName string) {
  p.Name = newName
}

func main() {
  fmt.Println("=== When to Use Each ===")

  person := Person{Name: "Alice", Age: 17}

  // Value receiver methods (reading)
  fmt.Println(person.Greet())
  fmt.Println("Is adult?", person.IsAdult())

  // Pointer receiver methods (modifying)
  fmt.Println("\nBefore birthday:", person.Age)
  person.HaveBirthday()
  fmt.Println("Is adult now?", person.IsAdult())

  fmt.Println("\nRenaming...")
  person.Rename("Alicia")
  fmt.Println(person.Greet())

  fmt.Println("\n=== Guidelines ===")
  fmt.Println("Use POINTER receiver when:")
  fmt.Println("  - You need to modify the struct")
  fmt.Println("  - The struct is large")
  fmt.Println("\nUse VALUE receiver when:")
  fmt.Println("  - You only read data")
  fmt.Println("  - The struct is small")
}
