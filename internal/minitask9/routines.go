package minitask9

import (
	"fmt"
	"time"
)

func MakeBed() {
	fmt.Println("Making bed...")
	time.Sleep(10 * 100 * time.Millisecond)
	fmt.Println("Bed is made!")
}

func Breakfast() {
	fmt.Println("Preparing breakfast...")
	time.Sleep(10 * 100 * time.Millisecond)
	fmt.Println("Breakfast is ready, eating breakfast!")
}

func TakeCoffe() {
	fmt.Println("Preparing coffe...")
	time.Sleep(7 * 100 * time.Millisecond)
	fmt.Println("Coffe is ready, taking coffee!")
}

func Shower() {
	time.Sleep(100 * time.Millisecond)
	fmt.Println("Taking shower...")
	time.Sleep(6 * 100 * time.Millisecond)
	fmt.Println("Shower done!")
}

func WarmUpVehicle() {
	fmt.Println("Warming up vehicle")
	time.Sleep(5 * 100 * time.Millisecond)
	fmt.Println("Vehicle warmed up!")
}

func DressUp() {
	time.Sleep(100 * time.Millisecond)
	fmt.Println("Dressing up...")
	time.Sleep(6 * 100 * time.Millisecond)
	fmt.Println("All dressed up!")
}
