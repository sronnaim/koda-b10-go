package minitask5

import (
	"fmt"
)

func HandleSearch() {
  names := []string{"Ann Smith", "John Doe", "Jane Doe", "Michael Johnson", "Sarah Williams","David Brown", "Emily Davis", "Daniel Miller", "Budi Santoso", "Siti Rahayu", "Agus Setiawan", "Dewi Lestari", "Andi Pratama", "Rina Wulandari", "Eko Prasetyo", "Putri Anggraini", "Rizky Ramadhan", "Ayu Permata", "Bambang Wijaya", "Fitri Handayani",}

  fmt.Println(searchName(names, "bitch"))
}