package structs

import "testing"

func hasEffect(user *User, effectName string) bool {
	for _, effect := range user.Effects {
		if effect.Name == effectName {
			return true
		}
	}
	return false
}

func ensureHasEffects(t *testing.T, user *User, effects ...*Effect) {
	for _, effect := range effects {
		if !hasEffect(user, effect.Name) {
			t.Errorf("User should have effect %q", effect.Name)
		}
	}
}

func ensureNotHasEffects(t *testing.T, user *User, effects ...*Effect) {
	for _, effect := range effects {
		if hasEffect(user, effect.Name) {
			t.Errorf("User should not have effect %q", effect.Name)
		}
	}
}

var testEffect1 = Effect{
	Name: "Test1",
}
var testEffect2 = Effect{
	Name: "Test2",
}
var testEffect3 = Effect{
	Name: "Test3",
}

func Test_RemoveUserEffect(t *testing.T) {
	user := User{
		Effects: []*Effect{
			&testEffect1,
			&testEffect2,
			&testEffect3,
		},
	}

	user.RemoveEffect(&testEffect2)
	ensureHasEffects(t, &user, &testEffect1, &testEffect3)
	ensureNotHasEffects(t, &user, &testEffect2)
}

func Test_RemoveUserEffect_SameEffectMultipleTimes(t *testing.T) {
	user := User{
		Effects: []*Effect{
			&testEffect1,
			&testEffect2,
			&testEffect2,
			&testEffect2,
			&testEffect2,
			&testEffect2,
			&testEffect3,
		},
	}

	user.RemoveEffect(&testEffect2)
	ensureHasEffects(t, &user, &testEffect1, &testEffect3)
	ensureNotHasEffects(t, &user, &testEffect2)
}

func TestUserOverheatingUsesBucketThresholds(t *testing.T) {
	user := &User{}
	user.OverheatingPoints = 90
	if user.IsOverheating() {
		t.Fatal("user should not overheat at 90 points")
	}
	user.OverheatingPoints = 91
	if !user.IsOverheating() {
		t.Fatal("user should overheat above 90 points")
	}
	if user.CanParticipateInEvent(1) {
		t.Fatal("overheated user should be blocked from participating")
	}
	user.OverheatingPoints = 40
	if !user.IsOverheating() {
		t.Fatal("user should remain overheated at 40 points")
	}
	user.OverheatingPoints = 39
	if user.IsOverheating() {
		t.Fatal("user should leave overheating below 40 points")
	}
}

func TestUserOverheatingUpdatesStreaksAndDecay(t *testing.T) {
	user := &User{}
	user.RegisterEventParticipation(1)
	user.RegisterEventWin(1)
	user.RegisterEventParticipation(4)

	if user.ChampionshipParticipationStreak != 1 || user.ChampionshipAbsenceStreak != 0 || user.ChampionshipWinStreak != 0 {
		t.Fatalf("unexpected streaks: participation=%d absence=%d win=%d", user.ChampionshipParticipationStreak, user.ChampionshipAbsenceStreak, user.ChampionshipWinStreak)
	}
	if user.OverheatingPoints != 2 {
		t.Fatalf("expected two absences to reduce the bucket before participation, got %d points", user.OverheatingPoints)
	}

	user.RegisterEventWin(4)
	if user.ChampionshipWinStreak != 1 || user.OverheatingPoints != 4 {
		t.Fatalf("unexpected win streak or points: win=%d points=%d", user.ChampionshipWinStreak, user.OverheatingPoints)
	}
	user.RegisterEventParticipation(5)
	if user.ChampionshipAbsenceStreak != 0 || user.ChampionshipParticipationStreak != 2 || user.ChampionshipWinStreak != 1 {
		t.Fatalf("unexpected streak reset: participation=%d absence=%d", user.ChampionshipParticipationStreak, user.ChampionshipAbsenceStreak)
	}
}

func TestFirstEventDoesNotChargePreexistingSequences(t *testing.T) {
	user := &User{}

	user.RegisterEventParticipation(305)

	if user.OverheatingPoints != 1 || user.LastEventSequence != 305 || !user.OverheatingTrackingInitialized {
		t.Fatalf("first participation did not initialize a clean baseline: %+v", user)
	}

	user.RegisterEventParticipation(308)
	if user.OverheatingPoints != 1 || user.ChampionshipAbsenceStreak != 0 {
		t.Fatalf("absence decay should be clamped and reset on participation: %+v", user)
	}
}

func TestFirstWinInitializesEventSequence(t *testing.T) {
	user := &User{}

	user.RegisterEventWin(400)
	user.RegisterEventParticipation(401)

	if user.OverheatingPoints != 4 || user.LastEventSequence != 401 || !user.OverheatingTrackingInitialized {
		t.Fatalf("first win did not establish a safe sequence baseline: %+v", user)
	}
}

func TestOverheatingWinStreakAcceleratesAndCaps(t *testing.T) {
	user := &User{}
	for sequence := int64(1); sequence <= 27; sequence++ {
		user.RegisterEventParticipation(sequence)
		user.RegisterEventWin(sequence)
		if sequence == 10 && user.OverheatingPoints != 31 {
			t.Fatalf("10 consecutive wins should add the first streak bonus, got %d points", user.OverheatingPoints)
		}
		if sequence == 24 && (user.OverheatingPoints != 92 || !user.Overheating) {
			t.Fatalf("24 consecutive wins should cross the overheating threshold, got %d points", user.OverheatingPoints)
		}
	}

	if user.OverheatingPoints != 100 || !user.Overheating || user.ChampionshipWinStreak != 27 {
		t.Fatalf("win streak should reach and cap the bucket: %+v", user)
	}
}

func TestOverheatingAbsenceStreakCoolsAndUnlocks(t *testing.T) {
	user := &User{
		OverheatingPoints:              91,
		Overheating:                    true,
		LastEventSequence:              1,
		OverheatingTrackingInitialized: true,
	}

	for sequence := int64(2); sequence <= 18; sequence++ {
		if user.CanParticipateInEvent(sequence) {
			t.Fatalf("user should remain locked out at event sequence %d: %+v", sequence, user)
		}
	}
	if !user.CanParticipateInEvent(19) {
		t.Fatal("user should be able to participate after cooling below 40")
	}
	if user.Overheating || user.OverheatingPoints != 34 || user.ChampionshipAbsenceStreak != 17 {
		t.Fatalf("17 missed events should cool below 40: %+v", user)
	}
	user.RegisterEventParticipation(19)
	if user.OverheatingPoints != 35 || user.ChampionshipAbsenceStreak != 0 {
		t.Fatalf("unlocked participation should reset the absence streak: %+v", user)
	}
}

func TestRebuildChampionshipOverheatingActivatesThreshold(t *testing.T) {
	user := &User{}
	history := make([]OverheatingAction, 0, 62)
	for i := 1; i <= 31; i++ {
		sequence := int64(i)
		history = append(history,
			OverheatingAction{Sequence: sequence, Type: OverheatingParticipationAction},
			OverheatingAction{Sequence: sequence, Type: OverheatingWinAction},
		)
	}

	user.RebuildChampionshipOverheating(history)

	if user.OverheatingPoints != 100 || !user.Overheating {
		t.Fatalf("replayed wins should activate overheating: points=%d overheating=%v", user.OverheatingPoints, user.Overheating)
	}
}

func TestUserResetChampionshipOverheating(t *testing.T) {
	user := &User{
		ChampionshipParticipationStreak: 3,
		ChampionshipWinStreak:           4,
		ChampionshipAbsenceStreak:       5,
		OverheatingPoints:               91,
		Overheating:                     true,
		LastEventSequence:               12,
		OverheatingTrackingInitialized:  true,
		OverheatingLastEventWon:         true,
	}

	user.ResetChampionshipOverheating()

	if user.ChampionshipParticipationStreak != 0 || user.ChampionshipWinStreak != 0 || user.ChampionshipAbsenceStreak != 0 || user.OverheatingPoints != 0 || user.Overheating || user.LastEventSequence != 0 || user.OverheatingTrackingInitialized || user.OverheatingLastEventWon {
		t.Fatalf("championship overheating statistics were not reset: %+v", user)
	}
}
