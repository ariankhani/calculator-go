package calc

import (
    "errors"
    "math"
)

func Add(a, b float64) float64 {
    return a + b
}

func Sub(a, b float64) float64 {
    return a - b
}

func Mul(a, b float64) float64 {
    return a * b
}

func Div(a, b float64) (float64, error) {
    if b == 0 {
        return 0, errors.New("division by zero")
    }
    return a / b, nil
}

func Pow(a, b float64) float64 {
    return math.Pow(a, b)
}


func Factorial(n uint64) (uint64, error) {
    if n > 20 {
        return 0, errors.New("factorial result overflows uint64; n must be <= 20")
    }
    var res uint64 = 1
    for i := uint64(2); i <= n; i++ {
        res *= i
    }
    return res, nil
}
