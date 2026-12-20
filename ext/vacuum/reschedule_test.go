package vacuum

import (
	"sync"
	"testing"
	"time"
)

// Settings saved at the same moment leave one schedule running, not one per save (each extra loop vacuumed the
// databases again every period, until the app stopped).
func TestConcurrentRescheduleKeepsOneLoop(t *testing.T) {
	app := testApp(t)
	if err := SaveSettings(app, Settings{Enabled: true, Every: "1h"}); err != nil {
		t.Fatal(err)
	}
	v := &appVacuum{app: app}
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			v.reschedule()
		}()
	}
	close(start)
	wg.Wait()
	waitLoops := func(want int32) {
		t.Helper()
		deadline := time.Now().Add(3 * time.Second)
		for scheduleLoops.Load() != want {
			if time.Now().After(deadline) {
				t.Fatalf("%d schedule loops running, want %d", scheduleLoops.Load(), want)
			}
			time.Sleep(10 * time.Millisecond)
		}
	}
	waitLoops(1)
	v.stop()
	waitLoops(0)
}
