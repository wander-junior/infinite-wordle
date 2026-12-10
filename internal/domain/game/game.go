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
	GoalWord    [constants.WordLength]rune
	State       GameState
	Plays       [constants.MaxTries]WordTry
	CurrentTurn int
}

type GameErr string

var (
	ErrGoalWordTooBig             = GameErr("goal word is too big")
	ErrGoalWordTooSmall           = GameErr("goal word is too small")
	ErrGoalWordWithEmptyLetter    = GameErr("goal word contains empty space")
	ErrGoalWordWithInvalidLetter  = GameErr("goal word contains special character")
	ErrGameAlreadyFinished        = GameErr("game already finished")
	ErrGuessWordTooShort          = GameErr("guess word too short")
	ErrGuessWordTooLong           = GameErr("guess word too long")
	ErrGuessWordWithInvalidLetter = GameErr("guess word contains invalid character")
	ErrGuessWordWithEmptyLetter   = GameErr("guess word contains empty character")
)

func (e GameErr) Error() string {
	return string(e)
}

func InitializeGame(goalWord string) (*Game, error) {
	if len(goalWord) > constants.WordLength {
		return &Game{}, ErrGoalWordTooBig
	}

	if len(goalWord) < constants.WordLength {
		return &Game{}, ErrGoalWordTooSmall
	}

	if strings.Contains(goalWord, " ") {
		return &Game{}, ErrGoalWordWithEmptyLetter
	}

	for _, r := range goalWord {
		if !unicode.IsLetter(r) {
			return &Game{}, ErrGoalWordWithInvalidLetter
		}
	}

	runes := []rune(strings.ToLower(goalWord))

	return &Game{
		GoalWord:    [constants.WordLength]rune(runes),
		State:       GameRunning,
		Plays:       [constants.MaxTries]WordTry{},
		CurrentTurn: 0,
	}, nil
}

func (g *Game) Play(guessWord string) error {
	if g.State != GameRunning {
		return ErrGameAlreadyFinished
	}

	if len(guessWord) > constants.WordLength {
		return ErrGuessWordTooLong
	}

	if len(guessWord) < constants.WordLength {
		return ErrGuessWordTooShort
	}

	for _, r := range guessWord {
		if unicode.IsSpace(r) {
			return ErrGuessWordWithEmptyLetter
		}
		if !unicode.IsLetter(r) {
			return ErrGuessWordWithInvalidLetter
		}
	}

	runes := [constants.WordLength]rune([]rune(guessWord))
	letterRes, guessErr := GuessWord(g.GoalWord, runes)

	if guessErr != nil {
		return guessErr
	}

	g.Plays[g.CurrentTurn] = letterRes
	g.CurrentTurn += 1

	if letterRes.Status == CorrectTry {
		g.State = Victory
	} else if g.CurrentTurn == constants.MaxTries {
		g.State = Defeat
	}

	return nil
}
