package helpers

import "time"

func ServeUntilStopped() {
	for {
		time.Sleep(time.Hour)
	}
}
