package minitask5

import "strings"

func searchName(slice []string, keyword string) []string {
  foundSlice := []string{}

  for _, n := range slice {
    if strings.Contains(strings.ToLower(n), strings.ToLower(keyword)) {
      foundSlice = append(foundSlice, n)
    }
  }

  return foundSlice
}