package minitask9

import (
	"fmt"
	"sync"
)

func HandleRoutine() {
	var wg sync.WaitGroup

	MakeBed()

	wg.Go(Breakfast)
	wg.Go(TakeCoffe)
	wg.Go(Shower)
	wg.Wait()

	wg.Go(WarmUpVehicle)
	wg.Go(DressUp)
	wg.Wait()

	fmt.Println("All is ready! Going off to work...")
}
