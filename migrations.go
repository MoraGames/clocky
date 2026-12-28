package main

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/MoraGames/clockyuwu/events"
	"github.com/MoraGames/clockyuwu/pkg/types"
	"github.com/MoraGames/clockyuwu/structs"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

const currentOverheatingModelVersion = 2

func manageMigrations(utils types.Utils) {
	fixBrokenActivityStreakBonusesEffectsMigration()

	changed, err := rebuildChampionshipOverheatingFromTrackers(
		Users,
		UserTrackers,
		events.Events,
		events.CurrentChampionship,
	)
	if err != nil {
		utils.Logger.WithError(err).Error("Unable to fully rebuild championship overheating")
	}
	if changed {
		saveUsers(utils)
	}
}

func rebuildChampionshipOverheatingFromTrackers(
	users map[int64]*structs.User,
	userTrackers events.UserTrackersMap,
	eventData *events.EventsData,
	championship *structs.Championship,
) (bool, error) {
	if eventData == nil || championship == nil || championship.StartDate.IsZero() {
		return false, fmt.Errorf("events or championship data is unavailable")
	}

	changed := false
	var migrationErrors []string
	for userID, user := range users {
		if user == nil {
			continue
		}

		if user.OverheatingPoints < 0 {
			user.OverheatingPoints = 0
			user.Overheating = false
			changed = true
		}
		if user.OverheatingModelVersion == currentOverheatingModelVersion {
			continue
		}

		hadOverheatingState := user.OverheatingPoints != 0 ||
			user.Overheating ||
			user.LastEventSequence != 0 ||
			user.ChampionshipParticipationStreak != 0 ||
			user.ChampionshipWinStreak != 0 ||
			user.ChampionshipAbsenceStreak != 0
		tracker := userTrackers[userID]
		overheatingEvents, participationCount, winCount, err := championshipOverheatingHistory(
			tracker,
			eventData,
			championship.StartDate,
		)
		if err == nil && (user.DailyEventPartecipations != user.ChampionshipEventPartecipations ||
			user.DailyEventWins != user.ChampionshipEventWins ||
			participationCount != user.ChampionshipEventPartecipations ||
			winCount != user.ChampionshipEventWins) {
			err = fmt.Errorf(
				"tracker counts participation/wins %d/%d do not match daily/championship counts %d/%d and %d/%d",
				participationCount,
				winCount,
				user.DailyEventPartecipations,
				user.DailyEventWins,
				user.ChampionshipEventPartecipations,
				user.ChampionshipEventWins,
			)
		}

		user.ResetChampionshipOverheating()
		changed = changed || hadOverheatingState
		if err != nil {
			migrationErrors = append(migrationErrors, fmt.Sprintf("user %d: %v", userID, err))
			changed = true
			continue
		}

		user.RebuildChampionshipOverheating(overheatingEvents)
		user.OverheatingModelVersion = currentOverheatingModelVersion
		changed = true
	}

	if len(migrationErrors) > 0 {
		return changed, fmt.Errorf("%s", strings.Join(migrationErrors, "; "))
	}
	return changed, nil
}

func championshipOverheatingHistory(
	tracker *events.UserTracker,
	eventData *events.EventsData,
	championshipStart time.Time,
) ([]structs.OverheatingAction, int, int, error) {
	var actions []structs.OverheatingAction
	participations := make(map[int64]struct{})
	wins := make(map[int64]struct{})
	if tracker != nil {
		for _, dailyActivity := range tracker.DailyActivities {
			for _, activity := range dailyActivity.Activities {
				if activity.Type != structs.EventParticipationActivity && activity.Type != structs.EventWinActivity {
					continue
				}
				if activity.TelegramTime.Before(championshipStart) {
					continue
				}

				sequence := activity.EventSequence
				buttonCombo := activity.EventButtonCombo
				if sequence == 0 {
					eventName := activity.TelegramTime.Format("15:04")
					event, ok := eventData.Map[eventName]
					if !ok || event.Sequence == 0 || event.Time.Format("2006-01-02") != activity.TelegramTime.Format("2006-01-02") {
						return nil, 0, 0, fmt.Errorf("cannot map tracked event at %s to the current event sequence", activity.TelegramTime)
					}
					sequence = event.Sequence
					buttonCombo = event.ButtonCombo
				}

				at := activity.ServerCompletionTime
				if at.IsZero() {
					at = activity.TelegramTime
				}
				switch activity.Type {
				case structs.EventParticipationActivity:
					actions = append(actions, structs.OverheatingAction{
						Sequence: sequence,
						At:       at,
						Type:     structs.OverheatingParticipationAction,
					})
					participations[sequence] = struct{}{}
				case structs.EventWinActivity:
					if !buttonCombo {
						actions = append(actions, structs.OverheatingAction{
							Sequence: sequence,
							At:       at,
							Type:     structs.OverheatingParticipationAction,
						})
						participations[sequence] = struct{}{}
					}
					actions = append(actions, structs.OverheatingAction{
						Sequence: sequence,
						At:       at,
						Type:     structs.OverheatingWinAction,
					})
					wins[sequence] = struct{}{}
				}
			}
		}
	}

	sort.SliceStable(actions, func(i, j int) bool {
		if actions[i].Sequence != actions[j].Sequence {
			return actions[i].Sequence < actions[j].Sequence
		}
		if !actions[i].At.Equal(actions[j].At) {
			return actions[i].At.Before(actions[j].At)
		}
		return actions[i].Type < actions[j].Type
	})

	return actions, len(participations), len(wins), nil
}

func fixBrokenActivityStreakBonusesEffectsMigration() {
	for userId := range Users {
		Users[userId].RemoveEffect(structs.NoNegative)
		Users[userId].RemoveEffect(structs.ConsistentParticipant1)
		Users[userId].RemoveEffect(structs.ConsistentParticipant2)
		if Users[userId].DailyActivityStreak >= 21 {
			Users[userId].AddEffect(structs.NoNegative)
		} else if Users[userId].DailyActivityStreak >= 14 {
			Users[userId].AddEffect(structs.ConsistentParticipant2)
		} else if Users[userId].DailyActivityStreak >= 7 {
			Users[userId].AddEffect(structs.ConsistentParticipant1)
		}
	}
}

func AddTelegramUserToExistingUser(msgFrom *tgbotapi.User) {
	if user, exist := Users[msgFrom.ID]; exist {
		user.TelegramUser = msgFrom
		Users[msgFrom.ID] = user
	}
}
