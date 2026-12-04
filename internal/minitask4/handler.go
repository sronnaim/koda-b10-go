package minitask4

import "fmt"

func HandleProfile() {
  user1 := Profile{
    name: "Yusron",
    imageUrl: "https://picsum.photos/id/177/2515/1830",
    email: "yusron.ibnunaim@gmail.com",
    age: 25,
    isMarried: false,
    education: []Education{
      {
        orgName: "SMAN 31 Jakarta",
        programName: "MIPA",
      },
      {
        orgName: "UNJ",
        programName: "French Second Language Education",
      },
    },
  }

  users := []Profile{user1}

  for _, u := range users {
    fmt.Println(u)
  }
}