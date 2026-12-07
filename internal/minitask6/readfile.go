package minitask6

import (
	"fmt"
	"io"
	"os"
)

func readFile(filepath string) error {
    f, err := os.Open(filepath)
    
    if err != nil {
      return err
    }

    defer f.Close()

    data, err := io.ReadAll(f)

    if err != nil {
      panic(err)
    }

    fmt.Println(string(data))

    return nil
}