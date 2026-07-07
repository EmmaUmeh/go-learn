package main

import "fmt"

func main() {


    var intArr [4]int32
    intArr[1] = 124

    fmt.Println(&intArr[1])
    fmt.Println(intArr[1:4])
    
    fmt.Println("hello world")
    var intNum int = 10;
    fmt.Println(intNum);

    var floatNum float32 = 10.5;
    fmt.Println(floatNum);

    var intNum1 int = 100
    var intNum2 int = 2
    fmt.Println("Divide /", intNum1/intNum2);
    fmt.Println("Modulo %", intNum1%intNum2);

    myVar := "Hello"
    fmt.Println(myVar)

    var printValue string = "Heyyy thiss"
    PrintMe(printValue)

    var numberator int = 10
    var denominator int = 2
    result := IntDivide(numberator, denominator)
    fmt.Println("Result:", result)

    // array

    intArray := [...]int32{1,2,3}
    fmt.Println(intArray)

    var intSlice []int32 = []int32{4, 5, 6}
    fmt.Printf("The length is %v with values: %v\n", len(intSlice), cap(intSlice))

    intSlice   = append(intSlice, 7)
    fmt.Println(intSlice)
    fmt.Printf("The length is %v with values: %v\n", len(intSlice), cap(intSlice))

}

func PrintMe(printValue string){
    fmt.Println(printValue)
}

func IntDivide(numerator int, denominator int) int{
    fmt.Println("Divide:", numerator, denominator)

    var result int = numerator / denominator
    return result
}