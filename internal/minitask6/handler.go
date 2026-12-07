package minitask6

import (
	"fmt"
	"os"
	"path/filepath"
)

func HandleReadFile() {
  dir, err := os.Getwd()
  if err != nil {
    fmt.Println(err.Error())
  }

  validFp := filepath.Join(dir, "./internal/minitask6/hw.txt")
  invalidFp := filepath.Join(dir, "./invalid.txt")
  dirFp := filepath.Join(dir, "./internal")

  fps := []string{validFp, invalidFp, dirFp}

  for _, fp := range fps {
    func (){
      defer func(){
        err := recover()
        if err != nil {
          fmt.Printf("Error reading file: %s\n", err.(error).Error())
        }
      }()
  
      if err := readFile(fp); err != nil {
        fmt.Printf("Error opening file: %s\n", err.Error())
      }
    }()
  }
}