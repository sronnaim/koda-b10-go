package minitask5

import (
	"fmt"
	"strings"
)

func Run() {
  names := []string{"Ann Smith", "John Doe", "Jane Doe", "Michael Johnson", "Sarah Williams","David Brown", "Emily Davis", "Daniel Miller", "Budi Santoso", "Siti Rahayu", "Agus Setiawan", "Dewi Lestari", "Andi Pratama", "Rina Wulandari", "Eko Prasetyo", "Putri Anggraini", "Rizky Ramadhan", "Ayu Permata", "Bambang Wijaya", "Fitri Handayani",}

  fmt.Println(searchName(names, "bitch"))
}

func searchName(slice []string, keyword string) []string {
  foundSlice := []string{}

  for _, n := range slice {
    if strings.Contains(strings.ToLower(n), strings.ToLower(keyword)) {
      foundSlice = append(foundSlice, n)
    }
  }

  return foundSlice
}