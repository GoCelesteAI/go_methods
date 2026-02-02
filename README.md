# Go Methods Tutorial

Code examples from [Go Lesson 16: Methods](https://www.youtube.com/watch?v=YOUR_VIDEO_ID).

## Examples

### Method Basics (`method_basics.go`)
Learn how to define methods with receivers and call them using dot notation.

```go
func (r Rectangle) Area() float64 {
    return r.Width * r.Height
}

rect := Rectangle{Width: 10, Height: 5}
rect.Area() // 50
```

### Value vs Pointer Receivers (`method_choice.go`)
Understand when to use value receivers (reading) vs pointer receivers (modifying).

```go
// Value receiver - for reading
func (p Person) Greet() string {
    return fmt.Sprintf("Hello, I am %s!", p.Name)
}

// Pointer receiver - for modifying
func (p *Person) HaveBirthday() {
    p.Age++
}
```

### Pointer Receivers in Practice (`method_pointer.go`)
See why pointer receivers are essential for modifying struct data.

```go
func (c *Counter) Increment() {
    c.Value++  // Modifies the original
}
```

### Methods on Custom Types (`method_types.go`)
Add methods to any custom type, not just structs.

```go
type Celsius float64

func (c Celsius) ToFahrenheit() Fahrenheit {
    return Fahrenheit(c*9/5 + 32)
}
```

## Running the Examples

```bash
go run method_basics.go
go run method_choice.go
go run method_pointer.go
go run method_types.go
```

## Key Takeaways

- **Methods** are functions with a receiver argument
- **Value receivers** work on a copy (use for reading)
- **Pointer receivers** modify the original (use for modifying or large structs)
- You can add methods to **any custom type**, not just structs

## Subscribe

For more Go tutorials, subscribe to [CelesteAI](https://www.youtube.com/@GoCelesteAI)!
