package utils

import (
	"fmt"
	"strconv"
	"strings"
)

func ParseInput(line string) (cmd string, args []string) {
  input := strings.Fields(line)
  if len(input) == 0 {
    return "", nil
  }

  return input[0], input[1:]
}

func ParseUintArg(args []string, idx int, max uint) (uint64, error) {
  if len(args) <= idx {
    return 0, fmt.Errorf("missing argument %d", idx+1)
  }

  n, err := strconv.ParseUint(args[idx], 10, 64)

  if err != nil {
    return 0, err
  }

  if n > uint64(max) {
    return 0, fmt.Errorf("input cannot be more than %d", max)
  }

  return n, nil
}