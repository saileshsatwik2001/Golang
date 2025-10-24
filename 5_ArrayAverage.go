package main
import "fmt"

func main() {
    var n int
    fmt.Print("Enter number of elements: ")
    fmt.Scan(&n)

    arr := make([]int, n)
    sum := 0

    fmt.Println("Enter elements:")
    for i := 0; i < n; i++ {
        fmt.Scan(&arr[i])
        sum += arr[i]
    }

    avg := float64(sum) / float64(n)
    fmt.Println("Average =", avg)
}