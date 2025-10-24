package main
import "fmt"

func main() {
    var n, rev int
    fmt.Print("Enter a number: ")
    fmt.Scan(&n)

    temp := n
    for n != 0 {
        digit := n % 10
        rev = rev*10 + digit
        n /= 10
    }
    fmt.Println("Reverse of", temp, "is", rev)
}