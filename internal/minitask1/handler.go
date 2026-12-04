package minitask1

import (
	"fmt"
	"math"

	"github.com/sronnaim/koda-b10-go/internal/utils"
)

func HandleCircle(args []string) (string, error) {
  r, err := utils.ParseUintArg(args, 0, math.MaxUint64)

  if err != nil {
    return "", err
  }

  if 0 >= r {
    return "", fmt.Errorf("radius must be higher than 0")
  }

  area, circum := getCircleAreaAndCircum(r)

  return fmt.Sprintf("Area: %.2f\nCircum: %.2f\n", area, circum), nil
}