package minitask9

import "sync"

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

func (r Routine) Run() {
	var wg sync.WaitGroup

	for _, a := range r.activities {
		wg.Go(a.fn)
		if a.mode == "sync" {
			wg.Wait()
		}
	}

	wg.Wait()
}
