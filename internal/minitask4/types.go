package minitask4

type Education struct {
  orgName string
  programName string
}

type Profile struct {
  name string
  imageUrl string
  email string
  age uint8
  isMarried bool
  education []Education
}
