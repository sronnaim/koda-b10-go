package minitask3

import (
	"fmt"
	"slices"
)

func insertNext(value int, src []int, target int) ([]int, error) {
  targetIdx := slices.Index(src, target)

  if targetIdx == -1 {
    return nil, fmt.Errorf("Target could not be found on the slice")
  }

  return slices.Concat(src[:targetIdx + 1], []int{value}, src[targetIdx + 1:]), nil
}
