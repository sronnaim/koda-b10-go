package minitask1

import "math"

const phi float32 = math.Phi

func getCircleAreaAndCircum(r uint64) (area, circum float32) {
  area = calcCircleArea(r)
  circum = calcCircleCircum(r)

  return area, circum
}

func calcCircleArea(r uint64) float32 {
  return (phi * float32(r) * float32(r))
}

func calcCircleCircum(r uint64) float32 {
  return (2.0 * phi * float32(r))
}
