# linear-stats

# Project Documentation: Linear Regression and Pearson Correlation

This document provides an overview of the Go program designed to calculate and display the **Linear Regression Line** and the **Pearson Correlation Coefficient** from a given dataset.

---

## 1. Program Overview

The `main.go` program reads numerical data from a specified file. It assumes that the data in the file represents the Y-values of a graph, where the corresponding X-values are implicitly the line numbers (starting from 0). After reading the data, it performs the following statistical calculations:

- **Linear Regression Line**:  
  Determines the best-fit straight line through the data points, represented by the equation:

  ```
  y = ax + b
  ```

  where:
  - `a` is the slope
  - `b` is the y-intercept

- **Pearson Correlation Coefficient (r)**:  
  Measures the linear relationship between the X and Y variables. The value of `r` ranges from -1 to +1, where:
  - `+1` indicates a perfect positive linear relationship
  - `-1` indicates a perfect negative linear relationship
  - `0` indicates no linear relationship

---

## 2. File Structure

The project consists of a single Go source file:

```
main.go  // Contains logic for reading data, performing calculations, and printing results.
```

---

## 3. How to Run the Program

### Prerequisites
- Go (version 1.16 or higher recommended)

### Steps to Run

1. **Save the Code**  
   Ensure the provided Go code is saved in a file named `main.go`.

2. **Prepare Data File**  
   Create a text file (e.g., `data.txt`) containing your numerical data, with one Y-value per line. Example:

   ```
   189
   113
   121
   114
   145
   110
   ```

3. **Execute from Terminal**  
   Open your terminal or command prompt, navigate to the directory where `main.go` is located, and execute the program with the path to your data file as an argument:

   ```bash
   go run main.go <path_to_your_data_file>
   ```

   For example, if `data.txt` is in the same directory:

   ```bash
   go run main.go data.txt
   ```

---

## 4. Input Data Format

The program expects a **plain text file** where each line contains a single numerical value. These values are treated as the Y-coordinates. The X-coordinates are automatically generated as line numbers, starting from 0.

### Example `data.txt`:

```
189
113
121
114
145
110
```

This corresponds to:

- (X=0, Y=189)
- (X=1, Y=113)
- (X=2, Y=121)
- ...

---

## 5. Expected Output Format

After successful execution, the program will print the calculated values in the following format:

```
Linear Regression Line: y = <slope>x + <intercept>
Pearson Correlation Coefficient: <correlation_value>
```

- Slope and intercept values are formatted to **6 decimal places**
- Pearson correlation coefficient is formatted to **10 decimal places**

---

## 6. How to Test the Program

### Project Structure Example

```
your_project_root/
├── main.go
└── stat-bin-dockerized/
    └── stat-bin/
        └── data.txt
```

### Running the Program

From the appropriate directory:

```bash
go run main.go ../stat-bin-dockerized/stat-bin/data.txt
```

The program will read `data.txt` and output the statistical results to the console.

---

## 7. Error Handling

The program includes basic error handling for:

- Incorrect number of command-line arguments
- Failure to open the specified data file
- Invalid number format within the data file
- Insufficient data points (less than 2) to perform calculations
- Degenerate cases in:
  - **Linear Regression** (e.g., all X values are the same)
  - **Pearson Correlation** (e.g., no variance in X or Y)

In such scenarios, the output may return `0.0` for slope or coefficient.

---
