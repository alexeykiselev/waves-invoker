package internal

import (
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/ccoveille/go-safecast"
	"github.com/wavesplatform/gowaves/pkg/proto"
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

func CheckURL(s string) (*url.URL, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, errors.New("empty node URL")
	}
	if !strings.Contains(s, "//") {
		s = "//" + s
	}
	u, err := url.Parse(s)
	if err != nil {
		return nil, fmt.Errorf("invalid node URL %q: %w", s, err)
	}
	const (
		schemeHTTP  = "http"
		schemeHTTPS = "https"
	)
	if u.Scheme == "" {
		u.Scheme = schemeHTTP
	}
	if u.Scheme != schemeHTTP && u.Scheme != schemeHTTPS {
		return nil, fmt.Errorf("unsupported URL scheme %q", u.Scheme)
	}
	return u, nil
}

func ExtractSchemeOrZero(s string) proto.Scheme {
	s = strings.TrimSpace(s)
	if s == "" {
		return proto.Scheme(0)
	}
	return s[0]
}

func ParseTimestamp(s string) (time.Time, error) {
	const now = "now"
	s = strings.TrimSpace(s)
	if strings.ToLower(s) == now {
		return time.Now(), nil
	}
	if strings.HasPrefix(s, "+") || strings.HasPrefix(s, "-") {
		d, err := time.ParseDuration(s)
		if err != nil {
			return time.Time{}, fmt.Errorf("invalid relative time %q: %w", s, err)
		}
		return time.Now().Add(d), nil
	}
	t, err := parseTodayClock(s)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid absolute time %q: %w", s, err)
	}
	return t, nil
}

func parseTodayClock(s string) (time.Time, error) {
	tm, err := time.ParseInLocation(time.TimeOnly, s, time.Local)
	if err != nil {
		tm, err = time.ParseInLocation("15:04", s, time.Local)
		if err != nil {
			return time.Time{}, err
		}
	}
	now := time.Now()
	y, m, d := now.Date()
	h, min, sec := tm.Clock()
	return time.Date(y, m, d, h, min, sec, 0, time.Local), nil
}

func TimeToTimestamp(t time.Time) uint64 {
	return safecast.MustConvert[uint64](t.UnixMilli())
}
