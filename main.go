package main

import (
	"errors"
	"fmt"
	"math"
)

const phi float32 = math.Phi

func main() {
  if err := printTriangle(5); err != nil {
    fmt.Println(err.Error())
  }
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

func printTriangle(level uint8) error {
  if level < 3 {
    return errors.New("Min. 3 levels")
  }

  for i := range level {
    for range level - i {
      fmt.Print("* ")
    }
    fmt.Println("")
  }

  return nil
}
