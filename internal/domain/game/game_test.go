package game

import (
	"infinite-wordle/internal/constants"
	"infinite-wordle/internal/helpers"
	"testing"
)

func TestInitialize(t *testing.T) {
	t.Run("initialize correctly", func(t *testing.T) {
		got, _ := InitializeGame("guess")
		want := Game{GoalWord: [constants.WordLength]rune{'g', 'u', 'e', 's', 's'}, Plays: [constants.MaxTries]WordTry{}, State: GameRunning}

		AssertGameEqual(t, got, want)
	})

	t.Run("upper case", func(t *testing.T) {
		got, _ := InitializeGame("GUESS")
		want := Game{GoalWord: [constants.WordLength]rune{'g', 'u', 'e', 's', 's'}, Plays: [constants.MaxTries]WordTry{}, State: GameRunning}

		AssertGameEqual(t, got, want)
	})

	t.Run("word bigger than WordLength", func(t *testing.T) {
		_, got := InitializeGame("larger")
		want := ErrGoalWordTooBig

		helpers.AssertError(t, want, got)
	})

	t.Run("word smaller than WordLength", func(t *testing.T) {
		_, got := InitializeGame("tiny")
		want := ErrGoalWordTooSmall

		helpers.AssertError(t, want, got)
	})

	t.Run("word with empty letters", func(t *testing.T) {
		_, got := InitializeGame("gu es")
		want := ErrGoalWordWithEmptyLetter

		helpers.AssertError(t, want, got)
	})

	t.Run("word with invalid character", func(t *testing.T) {
		tests := []struct {
			name     string
			goalWord string
		}{
			{name: "special characters", goalWord: "@uess"},
			{name: "punctuation", goalWord: "g_ess"},
			{name: "emoji", goalWord: "g🔥"},
			{name: "number", goalWord: "gu32s"},
		}

		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				_, got := InitializeGame(tc.goalWord)
				want := ErrGoalWordWithInvalidLetter

				helpers.AssertError(t, got, want)
			})
		}
	})
}

func AssertGameEqual(t testing.TB, got, want Game) {
	t.Helper()

	if got != want {
		t.Errorf("got %+v want %+v", got, want)
	}
}
