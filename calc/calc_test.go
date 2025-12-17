package calc

import "testing"

func TestAddSubMul(t *testing.T) {
    if got := Add(2, 3); got != 5 {
        t.Fatalf("Add: expected 5, got %v", got)
    }
    if got := Sub(5, 3); got != 2 {
        t.Fatalf("Sub: expected 2, got %v", got)
    }
    if got := Mul(4, 2.5); got != 10 {
        t.Fatalf("Mul: expected 10, got %v", got)
    }
}

func TestDiv(t *testing.T) {
    if got, err := Div(10, 2); err != nil || got != 5 {
        t.Fatalf("Div(10,2): expected 5,nil got %v,%v", got, err)
    }
    if _, err := Div(1, 0); err == nil {
        t.Fatalf("Div by zero should return error")
    }
}

func TestPow(t *testing.T) {
    if got := Pow(2, 10); got != 1024 {
        t.Fatalf("Pow: expected 1024, got %v", got)
    }
}

func TestFactorial(t *testing.T) {
    if got, err := Factorial(5); err != nil || got != 120 {
        t.Fatalf("Factorial(5): expected 120,nil got %v,%v", got, err)
    }
    if _, err := Factorial(21); err == nil {
        t.Fatalf("Factorial overflow should return error")
    }
}
