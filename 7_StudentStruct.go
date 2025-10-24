package main
import "fmt"

type Student struct {
    Name  string
    Age   int
    Grade string
}

func main() {
    var s Student
    fmt.Print("Enter name, age, and grade: ")
    fmt.Scan(&s.Name, &s.Age, &s.Grade)

    fmt.Println("Student Details:")
    fmt.Println("Name:", s.Name)
    fmt.Println("Age:", s.Age)
    fmt.Println("Grade:", s.Grade)
}