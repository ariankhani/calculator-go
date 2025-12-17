package main

import (
    "bufio"
    "flag"
    "fmt"
    "os"
    "strconv"
    "strings"

    calcpkg "example.com/calc/calc"
)

func usageAndExit() {
    fmt.Fprintf(os.Stderr, "Usage:\n")
    fmt.Fprintf(os.Stderr, "  calc -op add -a 2 -b 3\n")
    fmt.Fprintf(os.Stderr, "  calc -op div -a 10 -b 2\n")
    fmt.Fprintf(os.Stderr, "  calc -op pow -a 2 -b 8\n")
    fmt.Fprintf(os.Stderr, "  calc -op fact -n 5\n")
    os.Exit(2)
}

func main() {
    op := flag.String("op", "", "operation: add, sub, mul, div, pow, fact")
    a := flag.Float64("a", 0, "first operand (float)")
    b := flag.Float64("b", 0, "second operand (float)")
    n := flag.Int("n", 0, "operand for factorial (integer)")
    flag.Parse()

    if *op == "" && len(os.Args) == 1 {
        interactiveMode()
        return
    }

    switch *op {
    case "add":
    fmt.Println(calcpkg.Add(*a, *b))
    case "sub":
    fmt.Println(calcpkg.Sub(*a, *b))
    case "mul":
    fmt.Println(calcpkg.Mul(*a, *b))
    case "div":
    if res, err := calcpkg.Div(*a, *b); err != nil {
            fmt.Fprintln(os.Stderr, "error:", err)
            os.Exit(1)
        } else {
            fmt.Println(res)
        }
    case "pow":
            fmt.Println(calcpkg.Pow(*a, *b))
    case "fact":
        if *n < 0 {
            fmt.Fprintln(os.Stderr, "error: n must be >= 0")
            os.Exit(1)
        }
    res, err := calcpkg.Factorial(uint64(*n))
        if err != nil {
            fmt.Fprintln(os.Stderr, "error:", err)
            os.Exit(1)
        }
        fmt.Println(res)
    default:
        if len(os.Args) >= 4 {
            posOp := os.Args[1]
            if posOp == "add" || posOp == "sub" || posOp == "mul" || posOp == "div" || posOp == "pow" {
                x, _ := strconv.ParseFloat(os.Args[2], 64)
                y, _ := strconv.ParseFloat(os.Args[3], 64)
                switch posOp {
                case "add":
                    fmt.Println(calcpkg.Add(x, y))
                case "sub":
                    fmt.Println(calcpkg.Sub(x, y))
                case "mul":
                    fmt.Println(calcpkg.Mul(x, y))
                case "div":
                    if res, err := calcpkg.Div(x, y); err != nil {
                        fmt.Fprintln(os.Stderr, "error:", err)
                        os.Exit(1)
                    } else {
                        fmt.Println(res)
                    }
                case "pow":
                    fmt.Println(calcpkg.Pow(x, y))
                }
                return
            }
        }
        usageAndExit()
    }
}


func interactiveMode() {
    reader := bufio.NewReader(os.Stdin)
    fmt.Print("Enter operation (+ - * / or add sub mul div): ")
    opRaw, _ := reader.ReadString('\n')
    op := strings.TrimSpace(opRaw)

    switch op {
    case "+":
        op = "add"
    case "-":
        op = "sub"
    case "*":
        op = "mul"
    case "/":
        op = "div"
    }

    fmt.Print("Enter first number: ")
    aRaw, _ := reader.ReadString('\n')
    aRaw = strings.TrimSpace(aRaw)
    aVal, err := strconv.ParseFloat(aRaw, 64)
    if err != nil {
        fmt.Fprintln(os.Stderr, "invalid number:", aRaw)
        os.Exit(1)
    }

    fmt.Print("Enter second number: ")
    bRaw, _ := reader.ReadString('\n')
    bRaw = strings.TrimSpace(bRaw)
    bVal, err := strconv.ParseFloat(bRaw, 64)
    if err != nil {
        fmt.Fprintln(os.Stderr, "invalid number:", bRaw)
        os.Exit(1)
    }

    switch op {
    case "add":
        fmt.Println(calcpkg.Add(aVal, bVal))
    case "sub":
        fmt.Println(calcpkg.Sub(aVal, bVal))
    case "mul":
        fmt.Println(calcpkg.Mul(aVal, bVal))
    case "div":
        if res, err := calcpkg.Div(aVal, bVal); err != nil {
            fmt.Fprintln(os.Stderr, "error:", err)
            os.Exit(1)
        } else {
            fmt.Println(res)
        }
    case "pow":
        fmt.Println(calcpkg.Pow(aVal, bVal))
    case "fact":
        // treat the first number as integer n
        if aVal < 0 {
            fmt.Fprintln(os.Stderr, "error: n must be >= 0")
            os.Exit(1)
        }
        res, err := calcpkg.Factorial(uint64(aVal))
        if err != nil {
            fmt.Fprintln(os.Stderr, "error:", err)
            os.Exit(1)
        }
        fmt.Println(res)
    default:
        fmt.Fprintln(os.Stderr, "unsupported operation:", op)
        os.Exit(1)
    }
}
