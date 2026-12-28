package main

import (
	"testing"
	"time"

	"github.com/MoraGames/clockyuwu/events"
	"github.com/MoraGames/clockyuwu/structs"
)

func TestRebuildChampionshipOverheatingFromTrackers(t *testing.T) {
	start := time.Date(2026, 12, 28, 0, 0, 0, 0, time.Local)
	users := map[int64]*structs.User{
		1: {
			DailyEventPartecipations:        2,
			DailyEventWins:                  2,
			ChampionshipEventPartecipations: 2,
			ChampionshipEventWins:           2,
			OverheatingPoints:               -1182,
			OverheatingModelVersion:         1,
			OverheatingTrackingInitialized:  true,
			LastEventSequence:               430,
		},
		2: {},
	}
	trackers := events.UserTrackersMap{
		1: {
			DailyActivities: []structs.DailyActivity{{
				Date: "2026-12-28",
				Activities: []structs.Activity{
					{
						TelegramTime:         start,
						ServerCompletionTime: start,
						Type:                 structs.EventWinActivity,
						EventSequence:        10,
					},
					{
						TelegramTime:         start.Add(5 * time.Minute),
						ServerCompletionTime: start.Add(5 * time.Minute),
						Type:                 structs.EventParticipationActivity,
						EventSequence:        12,
						EventButtonCombo:     true,
					},
					{
						TelegramTime:         start.Add(5 * time.Minute),
						ServerCompletionTime: start.Add(5*time.Minute + time.Second),
						Type:                 structs.EventWinActivity,
						EventSequence:        12,
						EventButtonCombo:     true,
					},
				},
			}},
		},
	}
	eventData := &events.EventsData{Map: events.EventsMap{
		"00:00": {Time: start, Enabled: true, Sequence: 10},
		"00:05": {Time: start.Add(5 * time.Minute), Enabled: true, Sequence: 12, ButtonCombo: true},
	}}

	changed, err := rebuildChampionshipOverheatingFromTrackers(
		users,
		trackers,
		eventData,
		&structs.Championship{StartDate: start},
	)
	if err != nil {
		t.Fatalf("rebuild returned an unexpected error: %v", err)
	}
	if !changed {
		t.Fatal("rebuild should report changed user state")
	}
	if users[1].OverheatingPoints != 5 ||
		users[1].LastEventSequence != 12 ||
		!users[1].OverheatingTrackingInitialized ||
		users[1].OverheatingModelVersion != currentOverheatingModelVersion {
		t.Fatalf("unexpected replayed state: %+v", users[1])
	}
	if users[2].OverheatingPoints != 0 ||
		users[2].Overheating ||
		users[2].OverheatingTrackingInitialized ||
		users[2].OverheatingModelVersion != currentOverheatingModelVersion {
		t.Fatalf("unplayed user should remain at a clean, uninitialized baseline: %+v", users[2])
	}

	changed, err = rebuildChampionshipOverheatingFromTrackers(
		users,
		trackers,
		eventData,
		&structs.Championship{StartDate: start},
	)
	if err != nil || changed {
		t.Fatalf("rebuilding an already migrated state should be a no-op, changed=%v err=%v", changed, err)
	}
}

func TestRebuildChampionshipOverheatingRejectsIncompleteTracker(t *testing.T) {
	start := time.Date(2026, 12, 28, 0, 0, 0, 0, time.Local)
	users := map[int64]*structs.User{
		1: {
			DailyEventPartecipations:        1,
			ChampionshipEventPartecipations: 1,
			OverheatingPoints:               -100,
		},
	}

	changed, err := rebuildChampionshipOverheatingFromTrackers(
		users,
		events.UserTrackersMap{},
		&events.EventsData{Map: events.EventsMap{}},
		&structs.Championship{StartDate: start},
	)
	if err == nil {
		t.Fatal("expected incomplete tracker history to be reported")
	}
	if !changed || users[1].OverheatingPoints != 0 || users[1].OverheatingTrackingInitialized {
		t.Fatalf("failed replay should leave a safe zero baseline and report changes: %+v", users[1])
	}
}
