package main

import (
	"fmt"
	"math"
)

const phi float32 = math.Phi

func main() {
  r := 67
  area, circum := getCircleAreaAndCircum((r))
  fmt.Printf("Area: %.2f\nCircumference: %.2f\n", area, circum)
}

func getCircleAreaAndCircum(r int) (area, circum float32) {
  area = calcCircleArea(r)
  circum = calcCircleCircum(r)

  return area, circum
}

func calcCircleArea(r int) float32 {
  return (phi * float32(r) * float32(r))
}

func calcCircleCircum(r int) float32 {
  return (2.0 * phi * float32(r))
}
