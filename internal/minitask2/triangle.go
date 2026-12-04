package minitask2

import (
	"fmt"
	"strings"
)

func createTriangle(level uint8) (string, error) {
  if level < 3 {
    return "", fmt.Errorf("Min. 3 levels")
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