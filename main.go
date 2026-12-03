package main

import "fmt"

func main() {
  printAreaAndCircum(67)
}

func printAreaAndCircum(r int) {
  fmt.Printf("Area: %.2f\n", calcArea((r)))
  fmt.Printf("Circumference: %.2f\n", calcCircum((r)))
}

func calcArea(r int) float32 {
    if r % 7 == 0 {
    return float32(r * r * 22) / 7
  } else {
    return (3.14 * float32(r) * float32(r))
  }
}

func calcCircum(r int) float32 {
  if r % 7 == 0 {
    return float32((2 * 22 * r) / 7)
  } else {
    return (2.0 * 3.14 * float32(r))
  }
}
