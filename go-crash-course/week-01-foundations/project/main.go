package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"calculator/calc"
)

func main() {
	calculator := calc.New()
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Println("╔════════════════════════════════════╗")
	fmt.Println("║       Go Calculator v1.0           ║")
	fmt.Println("║   Type 'help' for commands         ║")
	fmt.Println("╚════════════════════════════════════╝")
	fmt.Println()

	for {
		fmt.Print("> ")
		if !scanner.Scan() {
			break
		}

		input := strings.TrimSpace(scanner.Text())
		if input == "" {
			continue
		}

		if !handleCommand(calculator, input) {
			break // quit command was issued
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "Error reading input:", err)
	}
}

// handleCommand processes user input and returns false if the program should exit.
func handleCommand(c *calc.Calculator, input string) bool {
	parts := strings.Fields(input)
	if len(parts) == 0 {
		return true
	}

	command := strings.ToLower(parts[0])

	switch command {
	case "quit", "exit", "q":
		fmt.Println("Goodbye!")
		return false

	case "help", "?":
		printHelp()

	case "history", "h":
		printHistory(c)

	case "clear":
		c.History().Clear()
		c.ClearMemory()
		fmt.Println("History and memory cleared.")

	case "store", "s":
		handleStore(c, parts)

	case "recall", "r":
		fmt.Printf("Memory: %g\n", c.RecallMemory())

	case "last", "l":
		fmt.Printf("Last result: %g\n", c.LastResult())

	default:
		// Try to parse as arithmetic expression
		handleArithmetic(c, parts)
	}

	return true
}

func handleArithmetic(c *calc.Calculator, parts []string) {
	if len(parts) != 3 {
		fmt.Println("Invalid expression. Use format: <number> <operator> <number>")
		fmt.Println("Example: 5 + 3")
		return
	}

	a, err := strconv.ParseFloat(parts[0], 64)
	if err != nil {
		fmt.Printf("Invalid number: %s\n", parts[0])
		return
	}

	b, err := strconv.ParseFloat(parts[2], 64)
	if err != nil {
		fmt.Printf("Invalid number: %s\n", parts[2])
		return
	}

	op := parts[1]
	var result float64

	switch op {
	case "+":
		result = c.Add(a, b)
	case "-":
		result = c.Subtract(a, b)
	case "*", "x":
		result = c.Multiply(a, b)
	case "/":
		res, err := c.Divide(a, b)
		if err != nil {
			fmt.Println("Error:", err)
			return
		}
		result = res
	default:
		fmt.Printf("Unknown operator: %s (use +, -, *, /)\n", op)
		return
	}

	fmt.Printf("= %g\n", result)
}

func handleStore(c *calc.Calculator, parts []string) {
	if len(parts) < 2 {
		// Store last result if no value provided
		c.StoreMemory(c.LastResult())
		fmt.Printf("Stored last result: %g\n", c.LastResult())
		return
	}

	value, err := strconv.ParseFloat(parts[1], 64)
	if err != nil {
		fmt.Printf("Invalid number: %s\n", parts[1])
		return
	}

	c.StoreMemory(value)
	fmt.Printf("Stored: %g\n", value)
}

func printHistory(c *calc.Calculator) {
	entries := c.History().GetAll()
	if len(entries) == 0 {
		fmt.Println("No history yet.")
		return
	}

	fmt.Println("\nCalculation History:")
	fmt.Println("--------------------")
	for i, entry := range entries {
		timeAgo := formatTimeAgo(entry.Timestamp)
		fmt.Printf("%d. %s = %g (%s)\n", i+1, entry.Expression, entry.Result, timeAgo)
	}
	fmt.Println()
}

func formatTimeAgo(t time.Time) string {
	duration := time.Since(t)
	seconds := int(duration.Seconds())

	if seconds < 60 {
		return "just now"
	} else if seconds < 3600 {
		mins := seconds / 60
		if mins == 1 {
			return "1 min ago"
		}
		return fmt.Sprintf("%d mins ago", mins)
	} else {
		hours := seconds / 3600
		if hours == 1 {
			return "1 hour ago"
		}
		return fmt.Sprintf("%d hours ago", hours)
	}
}

func printHelp() {
	help := `
Available Commands:
───────────────────────────────────────
  <num> <op> <num>  Calculate (ops: + - * /)
                    Example: 5 + 3

  history, h        Show calculation history
  last, l           Show last result
  store [num], s    Store number in memory
                    (stores last result if no number given)
  recall, r         Recall number from memory
  clear             Clear history and memory
  help, ?           Show this help message
  quit, q           Exit calculator
───────────────────────────────────────
`
	fmt.Println(help)
}

