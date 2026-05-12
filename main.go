package main

import (
    "bufio"
    "fmt"
    "os"
    "strconv"
    "strings"
)

func main() {
    fmt.Println("Simple Calculator")
    fmt.Println("Enter expressions like: 4 + 5")
    fmt.Println("Supported operators: + - * / %")
    fmt.Println("Type quit or exit to leave.")

    scanner := bufio.NewScanner(os.Stdin)
    for {
        fmt.Print("calc> ")
        if !scanner.Scan() {
            fmt.Println()
            break
        }

        line := strings.TrimSpace(scanner.Text())
        if line == "" {
            continue
        }
        lower := strings.ToLower(line)
        if lower == "quit" || lower == "exit" {
            fmt.Println("Goodbye!")
            break
        }

        result, err := evaluateExpression(line)
        if err != nil {
            fmt.Printf("Error: %s\n", err)
            continue
        }

        fmt.Printf("= %v\n", result)
    }
}

func evaluateExpression(input string) (float64, error) {
    fields := strings.Fields(input)
    if len(fields) != 3 {
        return 0, fmt.Errorf("expected format: <number> <operator> <number>")
    }

    left, err := strconv.ParseFloat(fields[0], 64)
    if err != nil {
        return 0, fmt.Errorf("invalid number: %q", fields[0])
    }

    op := fields[1]

    right, err := strconv.ParseFloat(fields[2], 64)
    if err != nil {
        return 0, fmt.Errorf("invalid number: %q", fields[2])
    }

    switch op {
    case "+":
        return left + right, nil
    case "-":
        return left - right, nil
    case "*":
        return left * right, nil
    case "/":
        if right == 0 {
            return 0, fmt.Errorf("division by zero")
        }
        return left / right, nil
    case "%":
        if right == 0 {
            return 0, fmt.Errorf("division by zero")
        }
        return float64(int64(left) % int64(right)), nil
    default:
        return 0, fmt.Errorf("unsupported operator %q", op)
    }
}
