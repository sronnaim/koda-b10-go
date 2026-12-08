package routine

import (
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

func (r Routine) RunCh() {
	ch := make(chan bool)

	for i, a := range r.activities {
		go func() {
			a.fn()

			if a.mode == "sync" {
				ch <- true
			}

			if i == len(r.activities)-1 {
				close(ch)
			}
		}()

		if a.mode == "sync" {
			<-ch
		}
	}

}
