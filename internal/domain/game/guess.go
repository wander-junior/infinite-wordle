package game

import (
	"infinite-wordle/internal/constants"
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
	Letters [constants.WordLength]LetterResult
	Status  TryStatus
}

type LetterTry struct {
	Letter   rune
	position int
}

type GuessErr string

var (
	ErrWordWithInvalidLetter = GuessErr("the word contains invalid characters")
	ErrWordWithEmptyLetter   = GuessErr("the word contains empty letters")
	ErrInvalidLetter         = GuessErr("invalid character")
	ErrInvalidPosition       = GuessErr("invalid letter position")
	ErrEmptyLetter           = GuessErr("empty letter")
)

func (e GuessErr) Error() string {
	return string(e)
}

func guess_word(goal_word, guess_word [constants.WordLength]rune) (WordTry, error) {
	res_try := WordTry{
		Status: CorrectTry,
	}

	for i := range constants.WordLength {
		letter := LetterTry{guess_word[i], i}

		letter_res, err := guess_letter(goal_word, letter)

		if err == ErrEmptyLetter {
			return WordTry{}, ErrWordWithEmptyLetter
		}

		if err == ErrInvalidLetter {
			return WordTry{}, ErrWordWithInvalidLetter
		}

		if err != nil {
			return WordTry{}, err
		}

		res_try.Letters[i] = letter_res

		if letter_res.Status != CorrectPosition {
			res_try.Status = IncorrectTry
		}
	}

	return res_try, nil
}

func guess_letter(goal_word [constants.WordLength]rune, letter LetterTry) (LetterResult, error) {
	if letter.Letter == ' ' {
		return LetterResult{}, ErrEmptyLetter
	}

	if !unicode.IsLetter(letter.Letter) {
		return LetterResult{}, ErrInvalidLetter
	}

	if letter.position < 0 || letter.position >= constants.WordLength {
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
