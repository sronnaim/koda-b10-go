package minitask2

import "github.com/sronnaim/koda-b10-go/internal/utils"

func HandleTriangle(args []string) (string, error) {
  arg, err := utils.ParseUintArg(args, 0, 10)

  if err != nil {
    return "", err
  }

  return createTriangle(uint8(arg))
}