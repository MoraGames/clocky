package events

import (
	"testing"
	"time"
)

func TestPrepareSequenceResetDropsUnelapsedEvents(t *testing.T) {
	now := time.Date(2026, 12, 28, 12, 0, 0, 0, time.Local)
	data := &EventsData{
		NextEventSequence: 430,
		Map: EventsMap{
			"11:00": {Time: now.Add(-time.Hour), Enabled: true, Sequence: 300},
			"12:00": {Time: now, Enabled: true, Sequence: 305},
			"12:01": {Time: now.Add(time.Minute), Enabled: true, Sequence: 306},
			"12:02": {Time: now.Add(2 * time.Minute), Enabled: false},
		},
		Keys: EventsKeys{"12:03"},
	}

	data.prepareSequenceReset(now)
	data.Map["12:03"] = &Event{Time: now.Add(3 * time.Minute), Enabled: true}
	data.assignEventSequences()

	if data.NextEventSequence != 306 || data.Map["12:03"].Sequence != 306 {
		t.Fatalf("reset should continue after the last elapsed event, next=%d assigned=%d", data.NextEventSequence, data.Map["12:03"].Sequence)
	}
}
