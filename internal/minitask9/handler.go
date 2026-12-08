package minitask9

import (
	"fmt"
)

func HandleRoutine() {
	myRoutine := NewRoutine([]Activity{
		{mode: "sync", fn: MakeBed},
		{fn: Breakfast},
		{fn: TakeCoffe},
		{mode: "sync", fn: Shower},
		{fn: WarmUpVehicle},
		{fn: DressUp},
	})

	myRoutine.Run()
	fmt.Println("All is ready! Going off to work...")
}
