package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
)

// Calculator provides basic arithmetic operations
type Calculator struct {
	history []string
}

// NewCalculator creates a new calculator instance
func NewCalculator() *Calculator {
	return &Calculator{
		history: make([]string, 0),
	}
}

// Add performs addition and returns the result
func (c *Calculator) Add(a, b int) int {
	result := a + b
	c.addToHistory(fmt.Sprintf("%d + %d = %d", a, b, result))
	return result
}

// Subtract performs subtraction and returns the result
func (c *Calculator) Subtract(a, b int) int {
	result := a - b
	c.addToHistory(fmt.Sprintf("%d - %d = %d", a, b, result))
	return result
}

// Multiply performs multiplication and returns the result
func (c *Calculator) Multiply(a, b int) int {
	result := a * b
	c.addToHistory(fmt.Sprintf("%d * %d = %d", a, b, result))
	return result
}

// Divide performs division and returns the result
// Returns an error if division by zero is attempted
func (c *Calculator) Divide(a, b int) (int, error) {
	if b == 0 {
		return 0, fmt.Errorf("cannot divide by zero")
	}
	
	result := a / b
	c.addToHistory(fmt.Sprintf("%d / %d = %d", a, b, result))
	return result, nil
}

// ComplexCalculation performs a complex calculation with multiple conditions
func (c *Calculator) ComplexCalculation(x, y, z int) int {
	var result int
	
	if x > 0 {
		if y > 0 {
			if z > 0 {
				result = x + y + z
			} else if z < 0 {
				result = x + y - z
			} else {
				result = x + y
			}
		} else if y < 0 {
			if z > 0 {
				result = x - y + z
			} else {
				result = x - y - z
			}
		} else {
			result = x + z
		}
	} else if x < 0 {
		switch {
		case y > 0 && z > 0:
			result = y + z - x
		case y < 0 && z > 0:
			result = z - x - y
		case y > 0 && z < 0:
			result = y - x - z
		default:
			result = -x - y - z
		}
	} else {
		for i := 0; i < 5; i++ {
			if i%2 == 0 {
				result += y
			} else {
				result += z
			}
		}
	}
	
	c.addToHistory(fmt.Sprintf("complex(%d, %d, %d) = %d", x, y, z, result))
	return result
}

// GetHistory returns the calculation history
func (c *Calculator) GetHistory() []string {
	return c.history
}

// ClearHistory clears the calculation history
func (c *Calculator) ClearHistory() {
	c.history = make([]string, 0)
}

// addToHistory adds a calculation to the history (private method)
func (c *Calculator) addToHistory(calculation string) {
	c.history = append(c.history, calculation)
}

// ValidateInput validates if the input string can be converted to an integer
func ValidateInput(input string) (int, error) {
	value, err := strconv.Atoi(input)
	if err != nil {
		return 0, fmt.Errorf("invalid input: %s is not a number", input)
	}
	
	if value < -1000 || value > 1000 {
		return 0, fmt.Errorf("input out of range: %d must be between -1000 and 1000", value)
	}
	
	return value, nil
}

// ProcessMultipleOperations processes multiple operations in sequence
func ProcessMultipleOperations(calc *Calculator, operations []string) error {
	for i, op := range operations {
		switch op {
		case "add":
			if i+2 < len(operations) {
				a, err1 := ValidateInput(operations[i+1])
				b, err2 := ValidateInput(operations[i+2])
				if err1 != nil || err2 != nil {
					return fmt.Errorf("invalid operands for add operation")
				}
				calc.Add(a, b)
			}
		case "subtract":
			if i+2 < len(operations) {
				a, err1 := ValidateInput(operations[i+1])
				b, err2 := ValidateInput(operations[i+2])
				if err1 != nil || err2 != nil {
					return fmt.Errorf("invalid operands for subtract operation")
				}
				calc.Subtract(a, b)
			}
		case "multiply":
			if i+2 < len(operations) {
				a, err1 := ValidateInput(operations[i+1])
				b, err2 := ValidateInput(operations[i+2])
				if err1 != nil || err2 != nil {
					return fmt.Errorf("invalid operands for multiply operation")
				}
				calc.Multiply(a, b)
			}
		default:
			continue
		}
	}
	return nil
}

func main() {
	if len(os.Args) < 4 {
		fmt.Println("Usage: calculator <operation> <num1> <num2>")
		fmt.Println("Operations: add, subtract, multiply, divide")
		os.Exit(1)
	}
	
	operation := os.Args[1]
	
	a, err := ValidateInput(os.Args[2])
	if err != nil {
		log.Fatalf("Error with first number: %v", err)
	}
	
	b, err := ValidateInput(os.Args[3])
	if err != nil {
		log.Fatalf("Error with second number: %v", err)
	}
	
	calc := NewCalculator()
	
	var result int
	var calcErr error
	
	switch operation {
	case "add":
		result = calc.Add(a, b)
	case "subtract":
		result = calc.Subtract(a, b)
	case "multiply":
		result = calc.Multiply(a, b)
	case "divide":
		result, calcErr = calc.Divide(a, b)
		if calcErr != nil {
			log.Fatalf("Division error: %v", calcErr)
		}
	default:
		log.Fatalf("Unknown operation: %s", operation)
	}
	
	fmt.Printf("Result: %d\n", result)
	
	fmt.Println("History:")
	for _, entry := range calc.GetHistory() {
		fmt.Printf("  %s\n", entry)
	}
}