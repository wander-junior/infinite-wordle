package game

import (
	"errors"
	"infinite-wordle/constants"
	"testing"
)

func TestGuessWord(t *testing.T) {
	t.Run("correct guess", func(t *testing.T) {
		goal_word := [constants.WordLength]rune{'g', 'u', 'e', 's', 's'}
		tried_word := [constants.WordLength]rune{'g', 'u', 'e', 's', 's'}

		got, _ := guess_word(goal_word, tried_word)
		want := WordTry{
			Letters: [constants.WordLength]LetterResult{
				{Letter: 'g', Status: CorrectPosition},
				{Letter: 'u', Status: CorrectPosition},
				{Letter: 'e', Status: CorrectPosition},
				{Letter: 's', Status: CorrectPosition},
				{Letter: 's', Status: CorrectPosition},
			},
			Status: CorrectTry,
		}

		AssertWordTryEqual(t, got, want)
	})

	t.Run("incorrect guess", func(t *testing.T) {
		goal_word := [constants.WordLength]rune{'g', 'u', 'e', 's', 's'}
		tried_word := [constants.WordLength]rune{'w', 'r', 'o', 'n', 'g'}

		got, _ := guess_word(goal_word, tried_word)
		want := WordTry{
			Letters: [constants.WordLength]LetterResult{
				{Letter: 'w', Status: IncorrectLetter},
				{Letter: 'r', Status: IncorrectLetter},
				{Letter: 'o', Status: IncorrectLetter},
				{Letter: 'n', Status: IncorrectLetter},
				{Letter: 'g', Status: IncorrectPosition},
			},
			Status: IncorrectTry,
		}

		AssertWordTryEqual(t, got, want)
	})

	t.Run("upper case", func(t *testing.T) {
		goal_word := [constants.WordLength]rune{'g', 'u', 'e', 's', 's'}
		tried_word := [constants.WordLength]rune{'W', 'h', 'A', 'T', 'h'}

		got, _ := guess_word(goal_word, tried_word)
		want := WordTry{
			Letters: [constants.WordLength]LetterResult{
				{Letter: 'w', Status: IncorrectLetter},
				{Letter: 'h', Status: IncorrectLetter},
				{Letter: 'a', Status: IncorrectLetter},
				{Letter: 't', Status: IncorrectLetter},
				{Letter: 'h', Status: IncorrectLetter},
			},
			Status: IncorrectTry,
		}

		AssertWordTryEqual(t, got, want)
	})

	t.Run("word with empty letter", func(t *testing.T) {
		tried_word := [constants.WordLength]rune{'g', ' ', 'e', 's', 's'}
		goal_word := [constants.WordLength]rune{'g', 'u', 'e', 's', 's'}

		_, got := guess_word(goal_word, tried_word)
		want := ErrWordWithEmptyLetter

		AssertError(t, got, want)
	})

	t.Run("word with invalid character", func(t *testing.T) {
		tests := []struct {
			name       string
			tried_word [constants.WordLength]rune
		}{
			{name: "special characters", tried_word: [constants.WordLength]rune{'@', 'u', 'e', 's', 's'}},
			{name: "punctuation", tried_word: [constants.WordLength]rune{'g', '_', 'e', 's', 's'}},
			{name: "emoji", tried_word: [constants.WordLength]rune{'g', '🔥', 'e', 's', 's'}},
		}

		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				goal_word := [constants.WordLength]rune{'g', 'u', 'e', 's', 's'}

				_, got := guess_word(goal_word, tc.tried_word)
				want := ErrWordWithInvalidLetter

				AssertError(t, got, want)
			})
		}
	})
}

func TestGuessLetter(t *testing.T) {
	t.Run("correct position", func(t *testing.T) {
		goal_word := [constants.WordLength]rune{'g', 'u', 'e', 's', 's'}
		tried_letter := LetterTry{Letter: 'g', position: 0}

		got, _ := guess_letter(goal_word, tried_letter)
		want := LetterResult{Letter: 'g', Status: CorrectPosition}

		AssertLetterResultEqual(t, got, want)
	})

	t.Run("incorrect position", func(t *testing.T) {
		goal_word := [constants.WordLength]rune{'g', 'u', 'e', 's', 's'}
		tried_letter := LetterTry{Letter: 'g', position: 1}

		got, _ := guess_letter(goal_word, tried_letter)
		want := LetterResult{Letter: 'g', Status: IncorrectPosition}

		AssertLetterResultEqual(t, got, want)
	})

	t.Run("incorrect letter", func(t *testing.T) {
		goal_word := [constants.WordLength]rune{'g', 'u', 'e', 's', 's'}
		tried_letter := LetterTry{Letter: 'b', position: 4}

		got, _ := guess_letter(goal_word, tried_letter)
		want := LetterResult{Letter: 'b', Status: IncorrectLetter}

		AssertLetterResultEqual(t, got, want)
	})

	t.Run("upper case", func(t *testing.T) {
		goal_word := [constants.WordLength]rune{'g', 'u', 'e', 's', 's'}
		tried_letter := LetterTry{Letter: 'B', position: 4}

		got, _ := guess_letter(goal_word, tried_letter)
		want := LetterResult{Letter: 'b', Status: IncorrectLetter}

		AssertLetterResultEqual(t, got, want)
	})

	t.Run("negative position", func(t *testing.T) {
		goal_word := [constants.WordLength]rune{'g', 'u', 'e', 's', 's'}
		tried_letter := LetterTry{Letter: 'g', position: -1}

		_, got := guess_letter(goal_word, tried_letter)
		want := ErrInvalidPosition

		AssertError(t, got, want)
	})

	t.Run("position bigger than constants.WordLength", func(t *testing.T) {
		goal_word := [constants.WordLength]rune{'g', 'u', 'e', 's', 's'}
		tried_letter := LetterTry{Letter: 'g', position: 6}

		_, got := guess_letter(goal_word, tried_letter)
		want := ErrInvalidPosition

		AssertError(t, got, want)
	})

	t.Run("empty character", func(t *testing.T) {
		goal_word := [constants.WordLength]rune{'g', 'u', 'e', 's', 's'}
		tried_letter := LetterTry{Letter: ' ', position: 6}

		_, got := guess_letter(goal_word, tried_letter)
		want := ErrEmptyLetter

		AssertError(t, got, want)
	})

	t.Run("invalid character", func(t *testing.T) {
		tests := []struct {
			name      string
			character rune
		}{
			{name: "special characters", character: '@'},
			{name: "punctuation", character: '_'},
			{name: "emoji", character: '🔥'},
		}

		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				goal_word := [constants.WordLength]rune{'g', 'u', 'e', 's', 's'}
				tried_letter := LetterTry{Letter: tc.character, position: 0}

				_, got := guess_letter(goal_word, tried_letter)
				want := ErrInvalidLetter

				AssertError(t, got, want)
			})
		}
	})
}

func AssertError(t testing.TB, got, want error) {
	t.Helper()

	if got == nil {
		t.Fatal("didn't get an error but wanted one")
	}

	if !errors.Is(got, want) {
		t.Errorf("got %q want %q", got, want)
	}
}

func AssertWordTryEqual(t testing.TB, got, want WordTry) {
	t.Helper()

	if got != want {
		t.Errorf("got %+v want %+v", got, want)
	}
}

func AssertLetterResultEqual(t testing.TB, got, want LetterResult) {
	t.Helper()

	if got != want {
		t.Errorf("got %+v want %+v", got, want)
	}
}
