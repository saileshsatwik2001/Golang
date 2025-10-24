package main
import "fmt"

func square(x int) int {
    return x * x
}

func main() {
    var n int
    fmt.Print("Enter a number: ")
    fmt.Scan(&n)

    fmt.Println("Square =", square(n))
}