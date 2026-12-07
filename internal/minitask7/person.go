package minitask7

import (
	"fmt"
	"strings"
)

type Person struct {
  Name string
  Address string
  Phone string
}

func NewPerson(name, address, phone string) *Person {
  return &Person{
    Name: name,
    Address: address,
    Phone: phone,
  }
}

func (p *Person) print() {
  fmt.Printf("Name: %s\nAddress: %s\nPhone: %s\n", p.Name, p.Address, p.Phone)
}

func (p *Person) Greet(greeting string) {
  fmt.Printf("%s, %s!\n", strings.TrimSpace(greeting), p.Name)
}

func (p *Person) ChangeName(newName string) {
  p.Name = newName
}
