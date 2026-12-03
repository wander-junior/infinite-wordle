package game

import (
	"slices"
	"unicode"
)

type LetterStatus int

const (
	UnknownLetterStatus LetterStatus = iota
	CorrectPosition
	IncorrectLetter
	IncorrectPosition
)

type TryStatus int

const (
	UnknownWordStatus TryStatus = iota
	CorrectTry
	IncorrectTry
)

type LetterResult struct {
	Letter rune
	Status LetterStatus
}

type WordTry struct {
	Letters [5]LetterResult
	Status  TryStatus
}

type LetterTry struct {
	Letter   rune
	position int
}

type GuessErr string

var (
	ErrWordWithInvalidLetter = GuessErr("the word contains invalid characters")
	ErrInvalidLetter         = GuessErr("invalid character")
	ErrInvalidPosition       = GuessErr("invalid letter position")
)

func (e GuessErr) Error() string {
	return string(e)
}

func guess_word(goal_word, guess_word [5]rune) (WordTry, error) {
	return WordTry{}, nil
}

func guess_letter(goal_word [5]rune, letter LetterTry) (LetterResult, error) {
	if !unicode.IsLetter(letter.Letter) {
		return LetterResult{}, ErrInvalidLetter
	}

	if letter.position < 0 || letter.position >= 5 {
		return LetterResult{}, ErrInvalidPosition
	}

	normalizedLetter := unicode.ToLower(letter.Letter)

	if goal_word[letter.position] == normalizedLetter {
		return LetterResult{Letter: normalizedLetter, Status: CorrectPosition}, nil
	}

	if slices.Contains(goal_word[:], normalizedLetter) {
		return LetterResult{Letter: normalizedLetter, Status: IncorrectPosition}, nil
	}

	return LetterResult{Letter: normalizedLetter, Status: IncorrectLetter}, nil
}
