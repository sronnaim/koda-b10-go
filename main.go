package main

import (
	"bufio"
	"errors"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

const phi float32 = math.Phi

func main() {
  scanner := bufio.NewScanner(os.Stdin)

  prompt := fmt.Sprintf("Available command:\ncircle [Radius]\ntriangle [Level]\nexit\n> ")

  for fmt.Printf(prompt); scanner.Scan(); fmt.Printf(prompt) {
    input := strings.Split(scanner.Text(), " ")

    cmd := input[0]
    arg := input[1]

    if cmd == "circle" {
      if i, err := strconv.Atoi(arg); err != nil {
        fmt.Println(fmt.Errorf("Please provide a valid integer"));
        break
      } else {
        fmt.Println(getCircleAreaAndCircum(uint(i)))
      }
    } else if cmd == "triangle" {
      if i, err := strconv.Atoi(arg); err != nil {
        fmt.Println(fmt.Errorf("Please provide a valid integer"));
        break
      } else {
        if tri, err := createTriangle(uint8(i)); err != nil {
          fmt.Println(err)
          break
        } else {
          fmt.Println(tri)
        }
      }
    } else if cmd == "exit" {
      break
    } else {
      fmt.Println("Unknown command")
    }
  }
}

func getCircleAreaAndCircum(r uint) (area, circum float32) {
  area = calcCircleArea(r)
  circum = calcCircleCircum(r)

  return area, circum
}

func calcCircleArea(r uint) float32 {
  return (phi * float32(r) * float32(r))
}

func calcCircleCircum(r uint) float32 {
  return (2.0 * phi * float32(r))
}

func createTriangle(level uint8) (string, error) {
  if level < 3 {
    return "", errors.New("Min. 3 levels")
  }

  triangle := ""

  for i := range level {
    row := ""
    for range level - i {
      row = fmt.Sprintf("%s* ", row)
    }
    triangle = fmt.Sprintf("%s\n%s", triangle, row)
  }

  return strings.TrimSpace(triangle), nil
}
