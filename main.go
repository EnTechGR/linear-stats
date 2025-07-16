package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
)

// main function is the entry point of the program.
// It expects one command-line argument: the path to the data file.
func main() {
	// Check if the correct number of command-line arguments is provided.
	if len(os.Args) != 2 {
		fmt.Println("Usage: go run your-program.go <data_file_path>")
		os.Exit(1)
	}

	// Get the file path from the command-line arguments.
	filePath := os.Args[1]

	// Read the data from the specified file.
	x, y, err := readDataFromFile(filePath)
	if err != nil {
		fmt.Printf("Error reading data from file: %v\n", err)
		os.Exit(1)
	}

	// Ensure there is enough data to perform calculations.
	if len(x) < 2 {
		fmt.Println("Not enough data to perform calculations. Need at least 2 data points.")
		os.Exit(1)
	}

	// Calculate the linear regression line coefficients (a and b).
	a, b := calculateLinearRegression(x, y)

	// Calculate the Pearson Correlation Coefficient.
	r := calculatePearsonCorrelation(x, y)

	// Print the results in the specified format.
	fmt.Printf("Linear Regression Line: y = %.6fx + %.6f\n", a, b)
	fmt.Printf("Pearson Correlation Coefficient: %.10f\n", r)
}

// readDataFromFile reads numerical data from a given file path.
// It assumes each line contains a single Y-value, and the X-values are
// implicitly the line numbers (starting from 0).
func readDataFromFile(filePath string) ([]float64, []float64, error) {
	// Open the file.
	file, err := os.Open(filePath)
	if err != nil {
		return nil, nil, fmt.Errorf("could not open file: %w", err)
	}
	defer file.Close() // Ensure the file is closed when the function exits.

	var xValues []float64
	var yValues []float64
	scanner := bufio.NewScanner(file)
	lineNumber := 0

	// Iterate over each line in the file.
	for scanner.Scan() {
		line := scanner.Text()
		// Convert the line text to a float64.
		y, err := strconv.ParseFloat(line, 64)
		if err != nil {
			return nil, nil, fmt.Errorf("invalid number format in line %d: %w", lineNumber, err)
		}
		// Add the current line number as the X-value and the parsed number as the Y-value.
		xValues = append(xValues, float64(lineNumber))
		yValues = append(yValues, y)
		lineNumber++
	}

	// Check for any errors during scanning.
	if err := scanner.Err(); err != nil {
		return nil, nil, fmt.Errorf("error reading file: %w", err)
	}

	return xValues, yValues, nil
}

// calculateLinearRegression calculates the coefficients 'a' (slope) and 'b' (y-intercept)
// for the linear regression line y = ax + b.
func calculateLinearRegression(x, y []float64) (float64, float64) {
	n := float64(len(x)) // Number of data points.

	var sumX, sumY, sumXY, sumX2 float64
	for i := 0; i < int(n); i++ {
		sumX += x[i]
		sumY += y[i]
		sumXY += x[i] * y[i]
		sumX2 += x[i] * x[i]
	}

	// Calculate the slope 'a'.
	// Formula: a = (n * sum(xy) - sum(x) * sum(y)) / (n * sum(x^2) - (sum(x))^2)
	numeratorA := n*sumXY - sumX*sumY
	denominator := n*sumX2 - sumX*sumX

	// Handle the case where the denominator is zero to avoid division by zero.
	// This can happen if all X values are the same. In such a case, the line is vertical.
	// For practical purposes in linear regression, this usually means no unique linear fit.
	if denominator == 0 {
		// If all x values are the same, the slope is undefined or infinite.
		// For simplicity, we can return 0 for slope and the average of y for intercept,
		// or handle it as an error depending on requirements.
		// Here, we'll return 0 for slope and average Y for intercept, as it's the best
		// horizontal line fit in such a degenerate case.
		if n > 0 {
			return 0, sumY / n
		}
		return 0, 0 // No data points
	}

	a := numeratorA / denominator

	// Calculate the y-intercept 'b'.
	// Formula: b = (sum(y) * sum(x^2) - sum(x) * sum(xy)) / (n * sum(x^2) - (sum(x))^2)
	// Alternatively: b = mean(y) - a * mean(x)
	b := (sumY - a*sumX) / n

	return a, b
}

// calculatePearsonCorrelation calculates the Pearson Correlation Coefficient (r)
// between two sets of data (x and y).
func calculatePearsonCorrelation(x, y []float64) float64 {
	n := float64(len(x)) // Number of data points.

	var sumX, sumY, sumXY, sumX2, sumY2 float64
	for i := 0; i < int(n); i++ {
		sumX += x[i]
		sumY += y[i]
		sumXY += x[i] * y[i]
		sumX2 += x[i] * x[i]
		sumY2 += y[i] * y[i]
	}

	// Calculate the numerator of the Pearson correlation formula.
	numerator := n*sumXY - sumX*sumY

	// Calculate the denominators.
	denominatorX := n*sumX2 - sumX*sumX
	denominatorY := n*sumY2 - sumY*sumY

	// Handle cases where denominators might be zero (e.g., no variance in x or y).
	// This would result in an undefined correlation coefficient.
	if denominatorX <= 0 || denominatorY <= 0 {
		return 0.0 // Or NaN, depending on desired error representation.
	}

	// Calculate the Pearson Correlation Coefficient.
	// Formula: r = (n * sum(xy) - sum(x) * sum(y)) / sqrt([n * sum(x^2) - (sum(x))^2] * [n * sum(y^2) - (sum(y))^2])
	r := numerator / math.Sqrt(denominatorX*denominatorY)

	return r
}
