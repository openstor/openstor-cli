package cmd

import "github.com/openstor/openstor-cli/internal/notify"

func extraFSWatchEvents() []notify.Event { return nil }
func fsWatchNeedsRescan(event notify.EventInfo) bool {
	return event.Event()&notify.WindowsEventsLost != 0
}
