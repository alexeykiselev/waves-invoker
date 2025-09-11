package internal_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/alexeykiselev/waves-invoker/internal"
	"github.com/stretchr/testify/assert"
)

func TestIsValidFunctionName(t *testing.T) {
	long := strings.Repeat("a", 256)
	for i, test := range []struct {
		s   string
		err error
	}{
		{"foo", nil},
		{"_bar", nil},
		{"_baz_", nil},
		{"let", internal.ErrReservedWordAsIdentifier},
		{"strict", internal.ErrReservedWordAsIdentifier},
		{"base16", internal.ErrReservedWordAsIdentifier},
		{"base58", internal.ErrReservedWordAsIdentifier},
		{"base64", internal.ErrReservedWordAsIdentifier},
		{"true", internal.ErrReservedWordAsIdentifier},
		{"false", internal.ErrReservedWordAsIdentifier},
		{"if", internal.ErrReservedWordAsIdentifier},
		{"then", internal.ErrReservedWordAsIdentifier},
		{"else", internal.ErrReservedWordAsIdentifier},
		{"match", internal.ErrReservedWordAsIdentifier},
		{"case", internal.ErrReservedWordAsIdentifier},
		{"func", internal.ErrReservedWordAsIdentifier},
		{"FOLD", internal.ErrReservedWordAsIdentifier},
		{"let1", nil},
		{"letA", nil},
		{"_a_b_", nil},
		{"__a_b_", internal.ErrIdentifierWithDoubleUnderscore},
		{"_a__b_", internal.ErrIdentifierWithDoubleUnderscore},
		{"_a_b__", internal.ErrIdentifierWithDoubleUnderscore},
		{"1b", internal.ErrInvalidIdentifier},
		{"_1b", internal.ErrInvalidIdentifier},
		{long, internal.ErrIdentifierIsTooLong},
	} {
		t.Run(fmt.Sprintf("%d", i+1), func(t *testing.T) {
			assert.Equal(t, test.err, internal.CheckIdentifier(test.s))
		})
	}
}
