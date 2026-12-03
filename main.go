package main

import (
	"bufio"
	"errors"
	"fmt"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/sronnaim/koda-b10-go/internal/minitask5"
)

const phi float32 = math.Phi

func main() {
  // runMinitask2()
  // runMinitask3()
  // runMinitask4()
  minitask5.Run()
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

func insertNext(value int, src []int, target int) ([]int, error) {
  targetIdx := slices.Index(src, target)

  if targetIdx == -1 {
    return nil, fmt.Errorf("Target could not be found on the slice")
  }

  return slices.Concat(src[:targetIdx + 1], []int{value}, src[targetIdx + 1:]), nil
}

type Education struct {
  orgName string
  programName string
}

type Profile struct {
  name string
  imageUrl string
  email string
  age uint8
  isMarried bool
  education []Education
}

func runMinitask2() {
  scanner := bufio.NewScanner(os.Stdin)

  prompt := fmt.Sprintf("Available command:\ncircle [Radius]\ntriangle [Level]\nexit\n> ")

  for fmt.Printf(prompt); scanner.Scan(); fmt.Printf(prompt) {
    input := strings.Split(scanner.Text(), " ")
    cmd := input[0]

    if cmd == "circle" {
      arg := input[1]
      if i, err := strconv.Atoi(arg); err != nil {
        fmt.Println(fmt.Errorf("Please provide a valid integer"));
        break
      } else {
        fmt.Println(getCircleAreaAndCircum(uint(i)))
      }
    } else if cmd == "triangle" {
      arg := input[1]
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

func runMinitask3() {
  scores := []int{50, 75, 66, 20, 32, 90}
  moreScores := []int{66, 50, 75, 20, 32, 90}
  evenMoreScores := []int{50, 75, 20, 32, 90, 66}

  slices := [3][]int{scores, moreScores, evenMoreScores}

  for _, s := range slices {
    if newSlice, err := insertNext(88, s, 66); err != nil {
      fmt.Println(err)
      return
    } else {
      fmt.Println("================================")
      for _, num := range newSlice {
        fmt.Println(num)
      }
      fmt.Println("================================")
    }
  }
}

func runMinitask4() {
  user1 := Profile{
    name: "Yusron",
    imageUrl: "https://picsum.photos/id/177/2515/1830",
    email: "yusron.ibnunaim@gmail.com",
    age: 25,
    isMarried: false,
    education: []Education{
      {
        orgName: "SMAN 31 Jakarta",
        programName: "MIPA",
      },
      {
        orgName: "UNJ",
        programName: "French Second Language Education",
      },
    },
  }

  users := []Profile{user1}

  for _, u := range users {
    fmt.Println(u)
  }
}