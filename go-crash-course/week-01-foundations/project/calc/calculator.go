// Package calc provides calculator functionality with history tracking.
package calc

import (
	"calculator/history"
	"fmt"
)

// Calculator performs arithmetic operations and tracks results.
type Calculator struct {
	history    *history.History
	lastResult float64
	memory     float64
}

// New creates a new Calculator instance.
func New() *Calculator {
	return &Calculator{
		history: history.New(),
	}
}

// Add returns the sum of a and b.
func (c *Calculator) Add(a, b float64) float64 {
	result := add(a, b)
	c.lastResult = result
	c.history.Add(formatExpression(a, "+", b), result)
	return result
}

// Subtract returns the difference of a and b.
func (c *Calculator) Subtract(a, b float64) float64 {
	result := subtract(a, b)
	c.lastResult = result
	c.history.Add(formatExpression(a, "-", b), result)
	return result
}

// Multiply returns the product of a and b.
func (c *Calculator) Multiply(a, b float64) float64 {
	result := multiply(a, b)
	c.lastResult = result
	c.history.Add(formatExpression(a, "*", b), result)
	return result
}

// Divide returns the quotient of a and b.
// Returns an error if b is zero.
func (c *Calculator) Divide(a, b float64) (float64, error) {
	result, err := divide(a, b)
	if err != nil {
		return 0, err
	}
	c.lastResult = result
	c.history.Add(formatExpression(a, "/", b), result)
	return result, nil
}

// LastResult returns the result of the most recent calculation.
func (c *Calculator) LastResult() float64 {
	return c.lastResult
}

// StoreMemory saves a value to memory.
func (c *Calculator) StoreMemory(value float64) {
	c.memory = value
}

// RecallMemory retrieves the value stored in memory.
func (c *Calculator) RecallMemory() float64 {
	return c.memory
}

// ClearMemory resets the memory to zero.
func (c *Calculator) ClearMemory() {
	c.memory = 0
}

// History returns the calculator's history for inspection.
func (c *Calculator) History() *history.History {
	return c.history
}

// formatExpression creates a string representation of an operation.
func formatExpression(a float64, op string, b float64) string {
	return fmt.Sprintf("%g %s %g", a, op, b)
}

