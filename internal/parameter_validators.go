package internal

import (
	"errors"
	"regexp"
	"strings"
)

var (
	ErrIdentifierIsTooLong            = errors.New("identifier is too long")
	ErrReservedWordAsIdentifier       = errors.New("reserved word is used as an identifier")
	ErrIdentifierWithDoubleUnderscore = errors.New("identifier contains double underscores")
	ErrInvalidIdentifier              = errors.New("identifier is invalid")
)

var identificatorRE = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]*|_[A-Za-z][A-Za-z0-9_]*$`)

// CheckIdentifier checks the given string is a valid Ride identifier.
func CheckIdentifier(s string) error {
	const maxFunctionNameLenght = 255
	if len(s) > maxFunctionNameLenght {
		return ErrIdentifierIsTooLong
	}
	if isReserved(s) {
		return ErrReservedWordAsIdentifier
	}
	if strings.Contains(s, "__") {
		return ErrIdentifierWithDoubleUnderscore
	}
	if !identificatorRE.MatchString(s) {
		return ErrInvalidIdentifier
	}
	return nil
}

func isReserved(s string) bool {
	switch s {
	case "let", "strict", "base16", "base58", "base64", "true", "false", "if", "then", "else", "match", "case", "func",
		"FOLD":
		return true
	default:
		return false
	}
}
