package events

import (
	"encoding/json"
	"math"
	"os"
	"time"

	"github.com/MoraGames/clockyuwu/pkg/types"
	"github.com/sirupsen/logrus"
)

type SetSlice []*Set
type SetJsonSlice []*SetJson
type FuncMap map[string]func(h1, h2, m1, m2 int) bool
type Set struct {
	Name     string
	Pattern  string
	Typology string
	Enabled  bool
	Joker    bool
	Verify   func(h1, h2, m1, m2 int) bool
}
type SetJson struct {
	Name     string
	Pattern  string
	Typology string
	Enabled  bool
	Joker    bool
}

type SetFile struct {
	Slice      SetJsonSlice
	Expiration time.Time
}

const dailyExpirationGracePeriod = 2 * time.Second

var (
	SetsFunctions = FuncMap{
		//"Equal":            equal,
		"Short Equal": shortEqual,
		"Repeat":      repeat,
		"Mirror":      mirror,
		//"Rise":             rise,
		"Short Rise": shortRise,
		"Short Fall": shortFall,
		//"Rapid Rise":       rapidRise,
		"Short Rapid Rise": shortRapidRise,
		"Short Rapid Fall": shortRapidFall,
		"Double":           double,
		"Short Triple":     shortTriple,
		//"Perfect Square":   perfectSquare,
		"Equal Twins":   equalTwins,
		"Half":          half,
		"Flexible Rise": flexibleRise,
		"Perfect Cube":  perfectCube,
		"Blackjack":     blackJack,
		"Meridian":      meridian,
	}
	Sets     = defaultSets()
	SetsJson = SetFile{}

	AssignSetsFromSetsJson = func(utils types.Utils) {
		Sets = mergeSetsWithDefaults(SetsJson.Slice)
		SetsJson.Slice = Sets.ToJsonSlice()
		if SetsJson.Expiration.IsZero() {
			SetsJson.Expiration = currentDailyExpiration(time.Now())
		}
	}
	AssignSetsWithDefault = func(utils types.Utils) {
		Sets = defaultSets()
		SetsJson = SetFile{
			Slice:      Sets.ToJsonSlice(),
			Expiration: currentDailyExpiration(time.Now()),
		}
		SaveSetsOnFile(utils)
	}
	SetsFileValid = func(utils types.Utils) bool {
		return !SetsJson.Expiration.IsZero() && time.Now().Before(SetsJson.Expiration)
	}
)

func defaultSets() SetSlice {
	return SetSlice{
		//{"Equal", "aa:aa", "static", false, equal},
		{"Short Equal", "?a:aa", "static", false, false, shortEqual},
		{"Repeat", "ab:ab", "static", false, false, repeat},
		{"Mirror", "ab:ba", "static", false, false, mirror},
		//{"Rise", "ab:cd", "static", false, false, rise},
		{"Short Rise", "?a:bc", "static", false, false, shortRise},
		{"Short Fall", "?c:ba", "static", false, false, shortFall},
		//{"Rapid Rise", "ac:eg", "static", false, false, rapidRise},
		{"Short Rapid Rise", "?a:ce", "static", false, false, shortRapidRise},
		{"Short Rapid Fall", "?e:ca", "static", false, false, shortRapidFall},
		{"Double", "n:2*n", "static", false, false, double},
		{"Short Triple", "[unnamed]", "static", false, false, shortTriple},
		//{"Perfect Square", "[unnamed]", "static", false, false, perfectSquare},
		{"Equal Twins", "aa:bb", "static", false, false, equalTwins},
		{"Half", "2*n:n", "static", false, false, half},
		{"Flexible Rise", "a:b", "static", false, false, flexibleRise},
		{"Perfect Cube", "[unnamed]", "static", false, false, perfectCube},
		{"Blackjack", "[unnamed]", "static", false, false, blackJack},
		{"Meridian", "[unnamed]", "static", false, false, meridian},
	}
}

func SaveSetsOnFile(utils types.Utils) {
	setsFile, err := json.MarshalIndent(SetsJson, "", " ")
	if err != nil {
		utils.Logger.WithFields(logrus.Fields{"err": err}).Error("Error while marshalling Sets data")
		return
	}
	if err := os.WriteFile("files/sets.json", setsFile, 0644); err != nil {
		utils.Logger.WithFields(logrus.Fields{"err": err}).Error("Error while writing Sets data")
	}
}

func mergeSetsWithDefaults(persisted SetJsonSlice) SetSlice {
	defaultSlice := defaultSets()
	persistedByName := make(map[string]*SetJson, len(persisted))
	for _, set := range persisted {
		if set != nil {
			persistedByName[set.Name] = set
		}
	}

	merged := make(SetSlice, 0, len(defaultSlice))
	for _, defaultSet := range defaultSlice {
		persistedSet, exists := persistedByName[defaultSet.Name]
		if !exists || persistedSet == nil {
			merged = append(merged, defaultSet)
			continue
		}

		merged = append(merged, &Set{
			Name:     persistedSet.Name,
			Pattern:  persistedSet.Pattern,
			Typology: persistedSet.Typology,
			Enabled:  persistedSet.Enabled,
			Joker:    persistedSet.Joker,
			Verify:   defaultSet.Verify,
		})
	}

	return merged
}

func currentDailyExpiration(now time.Time) time.Time {
	expiration := time.Date(now.Year(), now.Month(), now.Day(), 23, 59, 30, 0, now.Location())
	if now.Before(expiration.Add(-dailyExpirationGracePeriod)) {
		return expiration
	}
	return expiration.AddDate(0, 0, 1)
}

func (s SetSlice) Find(name string) *Set {
	for _, set := range s {
		if set.Name == name {
			return set
		}
	}
	return nil
}

func (s SetSlice) ToJsonSlice() SetJsonSlice {
	jsonSlice := make(SetJsonSlice, 0)
	for _, set := range s {
		jsonSlice = append(jsonSlice, &SetJson{
			Name:     set.Name,
			Pattern:  set.Pattern,
			Typology: set.Typology,
			Enabled:  set.Enabled,
			Joker:    set.Joker,
		})
	}
	return jsonSlice
}

func (sj SetJsonSlice) ToSlice() SetSlice {
	slice := make(SetSlice, 0)
	for _, setjson := range sj {
		slice = append(slice, &Set{
			Name:     setjson.Name,
			Pattern:  setjson.Pattern,
			Typology: setjson.Typology,
			Enabled:  setjson.Enabled,
			Joker:    setjson.Joker,
			Verify:   SetsFunctions[setjson.Name],
		})
	}
	return slice
}

// Notes: The set is replaced by edits on repeat and mirror sets and the new "equal twins" set
// aa:aa
// func equal(h1, h2, m1, m2 int) bool {
// 	return h1 == h2 && h2 == m1 && m1 == m2
// }

// ?a:aa
func shortEqual(_, h2, m1, m2 int) bool {
	return h2 == m1 && m1 == m2
}

// ab:ab
func repeat(h1, h2, m1, m2 int) bool {
	return h1 == m1 && h2 == m2
}

// ab:ba
func mirror(h1, h2, m1, m2 int) bool {
	return h1 == m2 && h2 == m1
}

// Notes: The set is replaced by the new "flexible rise" set
// // ab:cd
// func rise(h1, h2, m1, m2 int) bool {
// 	return h2 == h1+1 && m1 == h2+1 && m2 == m1+1
// }

// ?a:bc
func shortRise(_, h2, m1, m2 int) bool {
	return m1 == h2+1 && m2 == m1+1
}

// ?c:ba
func shortFall(_, h2, m1, m2 int) bool {
	return m1 == m2+1 && h2 == m1+1
}

// Notes: The set is replaced by the new "flexible rise" set
// ac:eg
// func rapidRise(h1, h2, m1, m2 int) bool {
// 	return h2 == h1+2 && m1 == h2+2 && m2 == m1+2
// }

// ?a:ce
func shortRapidRise(_, h2, m1, m2 int) bool {
	return m1 == h2+2 && m2 == m1+2
}

// ?e:ca
func shortRapidFall(_, h2, m1, m2 int) bool {
	return m1 == m2+2 && h2 == m1+2
}

// n:2*n
func double(h1, h2, m1, m2 int) bool {
	return 2*((h1*10)+h2) == (m1*10)+m2
}

// [unnamed]
func shortTriple(_, h2, m1, m2 int) bool {
	return 3*h2 == (m1*10)+m2
}

// Notes: This set is deprecated in favor of the similar but smaller set "perfect cube"
// func perfectSquare(h1, h2, m1, m2 int) bool {
// 	total := (h1 * 1000) + (h2 * 100) + (m1 * 10) + (m2)
// 	sqrt := int(math.Sqrt(float64(total)))
// 	return (sqrt * sqrt) == total
// }

// aa:bb
func equalTwins(h1, h2, m1, m2 int) bool {
	return h1 == h2 && m1 == m2
}

// 2*n:n
func half(h1, h2, m1, m2 int) bool {
	return (h1*10 + h2) == (m1*10+m2)*2
}

// [unnamed]
func flexibleRise(h1, h2, m1, m2 int) bool {
	return (h2 == h1+1 || h2 == h1+2) && (m1 == h2+1 || m1 == h2+2) && (m2 == m1+1 || m2 == m1+2)
}

// [unnamed]
func perfectCube(h1, h2, m1, m2 int) bool {
	total := (h1 * 1000) + (h2 * 100) + (m1 * 10) + (m2)
	cbrt := int(math.Cbrt(float64(total)))
	return (cbrt * cbrt * cbrt) == total
}

// [unnamed]
func blackJack(h1, h2, m1, m2 int) bool {
	return h1+h2+m1+m2 == 21
}

// [unnamed]
func meridian(h1, h2, m1, m2 int) bool {
	h := h1*10 + h2
	m := m1*10 + m2
	return (h-m == 12 || m-h == 12) && h < 24 && m < 24
}
