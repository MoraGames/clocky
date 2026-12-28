package structs

import (
	"fmt"
	"strings"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type User struct {
	TelegramUser                    *tgbotapi.User
	TelegramID                      int64
	UserName                        string
	TotalPoints                     int
	TotalEventPartecipations        int
	TotalEventWins                  int
	DailyPoints                     int
	DailyEventPartecipations        int
	DailyEventWins                  int
	ChampionshipPoints              int
	ChampionshipEventPartecipations int
	ChampionshipEventWins           int
	TotalChampionshipPartecipations int
	TotalChampionshipWins           int
	DailyPartecipationStreak        int
	DailyActivityStreak             int
	ChampionshipParticipationStreak int
	ChampionshipWinStreak           int
	ChampionshipAbsenceStreak       int
	OverheatingPoints               int
	Overheating                     bool
	LastEventSequence               int64
	OverheatingTrackingInitialized  bool
	OverheatingLastEventWon         bool
	OverheatingModelVersion         int
	Effects                         []*Effect
	FirstParticipation              time.Time
}

type OverheatingActionType int

const (
	OverheatingParticipationAction OverheatingActionType = iota
	OverheatingWinAction
)

type OverheatingAction struct {
	Sequence int64
	At       time.Time
	Type     OverheatingActionType
}

type UserMinimal struct {
	TelegramID int64
	UserName   string
}

// DisplayName returns the @username when the user has one, falling back to
// their first and last name otherwise. Users without a @username (only a
// display name set) would otherwise be shown and stored with an empty name.
func DisplayName(telegramUser *tgbotapi.User) string {
	if telegramUser.UserName != "" {
		return telegramUser.UserName
	}
	return strings.TrimSpace(fmt.Sprintf("%s %s", telegramUser.FirstName, telegramUser.LastName))
}

func NewUser(telegramUser *tgbotapi.User) *User {
	return &User{TelegramUser: telegramUser, TelegramID: telegramUser.ID, UserName: DisplayName(telegramUser), Effects: make([]*Effect, 0), FirstParticipation: time.Now()}
}

func (u *User) RegisterEventParticipation(eventSequence int64) bool {
	if !u.OverheatingTrackingInitialized {
		u.LastEventSequence = eventSequence
		u.OverheatingTrackingInitialized = true
		u.OverheatingLastEventWon = false
	} else if eventSequence <= u.LastEventSequence {
		return true
	} else {
		if !u.OverheatingLastEventWon {
			u.ChampionshipWinStreak = 0
		}
		for missed := u.LastEventSequence + 1; missed < eventSequence; missed++ {
			u.registerOverheatingAbsence(missed)
		}
		u.LastEventSequence = eventSequence
	}

	u.ChampionshipParticipationStreak++
	u.ChampionshipAbsenceStreak = 0
	u.OverheatingLastEventWon = false
	u.addOverheatingPoints(1)
	u.updateOverheating()
	return true
}

func (u *User) RegisterEventWin(eventSequence int64) {
	if !u.OverheatingTrackingInitialized || eventSequence > u.LastEventSequence {
		u.RegisterEventParticipation(eventSequence)
	} else if eventSequence < u.LastEventSequence {
		u.addOverheatingPoints(2)
		return
	}
	if u.OverheatingLastEventWon {
		return
	}

	u.ChampionshipWinStreak++
	u.OverheatingLastEventWon = true
	u.addOverheatingPoints(2 + (u.ChampionshipWinStreak / 10))
}

func (u *User) CanParticipateInEvent(eventSequence int64) bool {
	if !u.IsOverheating() {
		return true
	}
	if !u.OverheatingTrackingInitialized {
		return false
	}

	for missed := u.LastEventSequence + 1; missed < eventSequence; missed++ {
		u.registerOverheatingAbsence(missed)
	}
	return !u.IsOverheating()
}

func (u *User) registerOverheatingAbsence(eventSequence int64) {
	u.ChampionshipParticipationStreak = 0
	u.ChampionshipWinStreak = 0
	u.ChampionshipAbsenceStreak++
	u.LastEventSequence = eventSequence
	u.OverheatingTrackingInitialized = true
	u.OverheatingLastEventWon = false
	absencePenalty := 1 + ((u.ChampionshipAbsenceStreak - 1) / 3)
	u.addOverheatingPoints(-absencePenalty)
}

func (u *User) ResetChampionshipOverheating() {
	u.ChampionshipParticipationStreak = 0
	u.ChampionshipWinStreak = 0
	u.ChampionshipAbsenceStreak = 0
	u.OverheatingPoints = 0
	u.Overheating = false
	u.LastEventSequence = 0
	u.OverheatingTrackingInitialized = false
	u.OverheatingLastEventWon = false
}

func (u *User) RebuildChampionshipOverheating(actions []OverheatingAction) {
	u.ResetChampionshipOverheating()
	for _, action := range actions {
		switch action.Type {
		case OverheatingParticipationAction:
			u.RegisterEventParticipation(action.Sequence)
		case OverheatingWinAction:
			u.RegisterEventWin(action.Sequence)
		}
	}
}

func (u *User) IsOverheating() bool {
	u.updateOverheating()
	return u.Overheating
}

func (u *User) addOverheatingPoints(points int) {
	u.OverheatingPoints = max(u.OverheatingPoints+points, 0)
	if u.OverheatingPoints > 100 {
		u.OverheatingPoints = 100
	}
	u.updateOverheating()
}

func (u *User) updateOverheating() {
	if u.OverheatingPoints < 0 {
		u.OverheatingPoints = 0
	}
	if u.Overheating {
		if u.OverheatingPoints < 40 {
			u.Overheating = false
		}
		return
	}
	if u.OverheatingPoints > 90 {
		u.Overheating = true
	}
}

func (u *User) Minimize() *UserMinimal {
	return &UserMinimal{u.TelegramID, u.UserName}
}

func (u *User) AddEffect(effectToAdd *Effect) {
	u.Effects = append(u.Effects, effectToAdd)
}

func (u *User) RemoveEffect(effectToRemove *Effect) {
	newUserEffects := make([]*Effect, 0)
	for _, userEffect := range u.Effects {
		if userEffect.Name != effectToRemove.Name {
			newUserEffects = append(newUserEffects, userEffect)
		}
	}
	u.Effects = newUserEffects
}

func (u *User) StringifyEffects(brackets bool) string {
	stringifiedEffects := ""
	for i, e := range u.Effects {
		if i != len(u.Effects)-1 {
			stringifiedEffects += fmt.Sprintf("%q, ", e.Name)
		} else {
			stringifiedEffects += fmt.Sprintf("%q", e.Name)
		}
	}
	if brackets {
		return "[" + stringifiedEffects + "]"
	}
	return stringifiedEffects
}
