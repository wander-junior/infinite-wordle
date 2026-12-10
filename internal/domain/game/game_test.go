package game

import (
	"infinite-wordle/internal/constants"
	"infinite-wordle/internal/helpers"
	"testing"
)

func TestInitialize(t *testing.T) {
	t.Run("initialize correctly", func(t *testing.T) {
		got, _ := InitializeGame("guess")
		want := Game{GoalWord: [constants.WordLength]rune{'g', 'u', 'e', 's', 's'}, Plays: [constants.MaxTries]WordTry{}, State: GameRunning, CurrentTurn: 0}

		AssertGameEqual(t, *got, want)
	})

	t.Run("upper case", func(t *testing.T) {
		got, _ := InitializeGame("GUESS")
		want := Game{GoalWord: [constants.WordLength]rune{'g', 'u', 'e', 's', 's'}, Plays: [constants.MaxTries]WordTry{}, State: GameRunning, CurrentTurn: 0}

		AssertGameEqual(t, *got, want)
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

func TestGamePlay(t *testing.T) {
	t.Run("wrong guess", func(t *testing.T) {
		tried_word := "wrong"

		newGame, _ := InitializeGame("guess")
		err := newGame.Play(tried_word)

		helpers.AssertErrorNil(t, err)
		AssertGameTurn(t, newGame.CurrentTurn, 1)
		AssertGameStatus(t, *newGame, GameRunning)
		AssertGameHistory(t, *newGame, [constants.MaxTries]string{tried_word})
	})

	t.Run("correct guess", func(t *testing.T) {
		tried_word := "world"

		newGame, _ := InitializeGame(tried_word)
		err := newGame.Play(tried_word)

		helpers.AssertErrorNil(t, err)
		AssertGameTurn(t, newGame.CurrentTurn, 1)
		AssertGameStatus(t, *newGame, Victory)
		AssertGameHistory(t, *newGame, [constants.MaxTries]string{tried_word})
	})

	t.Run("defeat", func(t *testing.T) {
		newGame, _ := InitializeGame("crush")

		allTries := [constants.MaxTries]string{"beach", "cloud", "spark", "lemon", "tiger", "orbit"}

		for _, try := range allTries {
			err := newGame.Play(try)
			helpers.AssertErrorNil(t, err)
		}

		AssertGameTurn(t, newGame.CurrentTurn, constants.MaxTries)
		AssertGameStatus(t, *newGame, Defeat)
		AssertGameHistory(t, *newGame, allTries)
	})

	t.Run("pass max atempts", func(t *testing.T) {
		newGame, _ := InitializeGame("crush")

		allTries := [constants.MaxTries + 1]string{"beach", "cloud", "spark", "lemon", "tiger", "orbit", "crush"}

		for i := range constants.MaxTries {
			newGame.Play(allTries[i])
		}

		err := newGame.Play(allTries[constants.MaxTries])

		helpers.AssertError(t, err, ErrGameAlreadyFinished)
		AssertGameTurn(t, newGame.CurrentTurn, constants.MaxTries)
		AssertGameStatus(t, *newGame, Defeat)
		AssertGameHistory(t, *newGame, [constants.MaxTries]string(allTries[:constants.MaxTries]))
	})

	t.Run("guess word too short", func(t *testing.T) {
		newGame, _ := InitializeGame("guess")
		got := newGame.Play("gues")
		want := ErrGuessWordTooShort

		AssertGameTurn(t, newGame.CurrentTurn, 0)
		helpers.AssertError(t, got, want)
	})

	t.Run("guess word too long", func(t *testing.T) {
		newGame, _ := InitializeGame("guess")
		got := newGame.Play("guesss")
		want := ErrGuessWordTooLong

		AssertGameTurn(t, newGame.CurrentTurn, 0)
		helpers.AssertError(t, got, want)
	})

	t.Run("guess with empty letter", func(t *testing.T) {
		newGame, _ := InitializeGame("guess")
		got := newGame.Play("gues ")
		want := ErrGuessWordWithEmptyLetter

		helpers.AssertError(t, want, got)
	})

	t.Run("guess word with invalid character", func(t *testing.T) {
		tests := []struct {
			name      string
			guessWord string
		}{
			{name: "special characters", guessWord: "@uess"},
			{name: "punctuation", guessWord: "g_ess"},
			{name: "emoji", guessWord: "g🔥"},
			{name: "number", guessWord: "gu32s"},
		}

		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				newGame, _ := InitializeGame("guess")
				got := newGame.Play(tc.guessWord)
				want := ErrGuessWordWithInvalidLetter

				AssertGameTurn(t, newGame.CurrentTurn, 0)
				helpers.AssertError(t, got, want)
			})
		}
	})

	t.Run("play after victory", func(t *testing.T) {
		newGame, _ := InitializeGame("guess")
		newGame.Play("guess")
		err := newGame.Play("wrong")

		AssertGameTurn(t, newGame.CurrentTurn, 1)
		helpers.AssertError(t, err, ErrGameAlreadyFinished)
	})
}

func AssertGameHistory(t testing.TB, gotGame Game, tries [constants.MaxTries]string) {
	t.Helper()

	for i, play := range gotGame.Plays {
		if tries[i] == "" && play == (WordTry{}) {
			break
		}

		if tries[i] == "" || play == (WordTry{}) {
			t.Errorf("Plays in %+v have different size than expected with %q", gotGame, tries)
			return
		}

		for j, letter := range play.Letters {
			if letter.Letter != rune(tries[i][j]) {
				t.Errorf("Expected letter %q to be %q", tries[i][j], letter.Letter)
			}
		}
	}
}

func AssertGameStatus(t testing.TB, gotGame Game, wantState GameState) {
	t.Helper()

	if gotGame.State != wantState {
		t.Errorf("Expected Game State to be %+v but got %+v", gotGame.State, wantState)
	}
}

func AssertGameTurn(t testing.TB, got, want int) {
	t.Helper()

	if want != got {
		t.Errorf("Expected turn to be %d got %d", want, got)
	}
}

func AssertGameEqual(t testing.TB, got, want Game) {
	t.Helper()

	if got != want {
		t.Errorf("\ngot %+v\n want %+v\n", got, want)
	}
}
