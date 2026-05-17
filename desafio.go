package main

import "fmt"

func main() {
    var kelvin float64
    var celsius float64

    fmt.Print("Digite a temperatura em Kelvin: ")
    fmt.Scan(&kelvin)

    celsius = kelvin - 273

    fmt.Printf("Temperatura em Celsius: %.2f°C\n", celsius)
}