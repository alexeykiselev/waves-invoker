package internal_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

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

func TestParseTimestamp(t *testing.T) {
	now := time.Now()
	for i, test := range []struct {
		s  string
		ts time.Time
	}{
		{"now", time.Now()},
		{"+5s", time.Now().Add(5 * time.Second)},
		{"+10m", time.Now().Add(10 * time.Minute)},
		{"10:45:00", time.Date(now.Year(), now.Month(), now.Day(), 10, 45, 0, 0, now.Location())},
		{"15:45", time.Date(now.Year(), now.Month(), now.Day(), 15, 45, 0, 0, now.Location())},
	} {
		t.Run(fmt.Sprintf("%d", i+1), func(t *testing.T) {
			ts, err := internal.ParseTimestamp(test.s)
			assert.NoError(t, err)
			assert.LessOrEqual(t, test.ts.Sub(ts).Abs().Round(time.Second), time.Second)
		})
	}
}
