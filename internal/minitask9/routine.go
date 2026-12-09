package minitask9

import (
	"fmt"
	"sync"
)

type Activity struct {
	mode string
	fn   func()
}

func NewActivity(mode string, fn func()) Activity {
	return Activity{
		mode: mode,
		fn:   fn,
	}
}

type Routine struct {
	activities []Activity
}

func NewRoutine(activities []Activity) Routine {
	return Routine{
		activities: activities,
	}
}

func (r Routine) RunWg() {
	var wg sync.WaitGroup

	for _, a := range r.activities {
		wg.Go(a.fn)
		if a.mode == "sync" {
			wg.Wait()
		}
	}

	wg.Wait()
}

func RunRoutine() {
	myRoutine := NewRoutine([]Activity{
		{mode: "sync", fn: MakeBed},
		{fn: Breakfast},
		{fn: TakeCoffe},
		{mode: "sync", fn: Shower},
		{fn: WarmUpVehicle},
		{fn: DressUp},
	})

	myRoutine.RunWg()
	fmt.Println("All is ready! Going off to work...")
}
