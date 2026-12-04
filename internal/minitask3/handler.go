package minitask3

import (
	"fmt"
)

func HandleInsert() {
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
