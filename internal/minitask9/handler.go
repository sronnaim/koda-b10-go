package minitask9

import "github.com/sronnaim/koda-b10-go/internal/minitask9/whiteboard"

func HandleMinitask9() {
	// myRoutine := NewRoutine([]Activity{
	// 	{mode: "sync", fn: MakeBed},
	// 	{fn: Breakfast},
	// 	{fn: TakeCoffe},
	// 	{mode: "sync", fn: Shower},
	// 	{fn: WarmUpVehicle},
	// 	{fn: DressUp},
	// })

	// fmt.Println("==========Running routine with WaitGroup==========")
	// myRoutine.RunWg()
	// fmt.Println("All is ready! Going off to work...")

	// fmt.Println("==========Running routine with channel==========")
	// myRoutine.RunCh()
	// fmt.Println("All is ready! Going off to work...")

	whiteboard.RunWhiteboard()
}
