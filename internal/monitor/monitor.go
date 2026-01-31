package monitor

import (
	"expvar"
)

var (
	EventsReceived  = expvar.NewInt("events_received")
	EventsAccepted  = expvar.NewInt("events_accepted")
	EventsDropped   = expvar.NewInt("events_dropped")
	EventsProcessed = expvar.NewInt("events_processed")
	BatchesFlushed  = expvar.NewInt("batches_flushed")
	BatchesFailed   = expvar.NewInt("batches_failed")
)

// IncEventsReceived increments the events received counter by n.
func IncEventsReceived(n int64) {
	EventsReceived.Add(n)
}

// IncEventsAccepted increments the events accepted counter by n.
func IncEventsAccepted(n int64) {
	EventsAccepted.Add(n)
}

// IncEventsDropped increments the events dropped counter by n.
func IncEventsDropped(n int64) {
	EventsDropped.Add(n)
}

// IncEventsProcessed increments the events processed counter by n.
func IncEventsProcessed(n int64) {
	EventsProcessed.Add(n)
}

// IncBatchesFlushed increments the batches flshed counter by n.
func IncBatchesFlushed(n int64) {
	BatchesFlushed.Add(n)
}

// IncBatchesFailed increments the batches failed counter by n.
func IncBatchesFailed(n int64) {
	BatchesFailed.Add(n)
}

// Stats returns a map of current metrics logic (for CLI usage where direct expvar access might be tricky remotely, though we'll use expvar mainly)
// Actually, since we are using expvar, we can rely on its HTTP endpoint, or read values directly for local stats.
func GetStats() map[string]int64 {
	return map[string]int64{
		"events_received":  parseExpvarInt(EventsReceived),
		"events_accepted":  parseExpvarInt(EventsAccepted),
		"events_dropped":   parseExpvarInt(EventsDropped),
		"events_processed": parseExpvarInt(EventsProcessed),
		"batches_flushed":  parseExpvarInt(BatchesFlushed),
		"batches_failed":   parseExpvarInt(BatchesFailed),
	}
}

func parseExpvarInt(v *expvar.Int) int64 {
	// expvar.Int.Value() returns int64
	return v.Value()
}
