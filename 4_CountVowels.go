package main
import "fmt"

func main() {
    var str string
    fmt.Print("Enter a string: ")
    fmt.Scan(&str)

    count := 0
    for _, ch := range str {
        if ch == 'a' || ch == 'e' || ch == 'i' || ch == 'o' || ch == 'u' ||
           ch == 'A' || ch == 'E' || ch == 'I' || ch == 'O' || ch == 'U' {
            count++
        }
    }
    fmt.Println("Number of vowels:", count)
}