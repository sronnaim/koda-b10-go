package minitask7

func HandlePerson() {
  p1 := NewPerson("Ujang", "Jl. Mangga No. 67", "085695450001")
  p1.print()
  p1.Greet("Whazzupppp")
  p1.ChangeName("Ujang Kang Galon")
  p1.Greet("Hellooww")
}