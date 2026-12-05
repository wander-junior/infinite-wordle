package game

import (
	"infinite-wordle/internal/constants"
	"strings"
	"unicode"
)

type GameState int

const (
	UnknownGameState GameState = iota
	GameRunning
	Victory
	Defeat
)

type Game struct {
	GoalWord [constants.WordLength]rune
	State    GameState
	Plays    [constants.MaxTries]WordTry
}

type GameErr string

var (
	ErrGoalWordTooBig            = GameErr("goal word is too big")
	ErrGoalWordTooSmall          = GameErr("goal word is too small")
	ErrGoalWordWithEmptyLetter   = GameErr("goal word contains empty space")
	ErrGoalWordWithInvalidLetter = GameErr("goal word contains special character")
)

func (e GameErr) Error() string {
	return string(e)
}

func InitializeGame(goalWord string) (Game, error) {
	if len(goalWord) > constants.WordLength {
		return Game{}, ErrGoalWordTooBig
	}

	if len(goalWord) < constants.WordLength {
		return Game{}, ErrGoalWordTooSmall
	}

	if strings.Contains(goalWord, " ") {
		return Game{}, ErrGoalWordWithEmptyLetter
	}

	for _, r := range goalWord {
		if !unicode.IsLetter(r) {
			return Game{}, ErrGoalWordWithInvalidLetter
		}
	}

	runes := []rune(strings.ToLower(goalWord))

	return Game{
		GoalWord: [constants.WordLength]rune(runes),
		State:    GameRunning,
		Plays:    [constants.MaxTries]WordTry{},
	}, nil
}
