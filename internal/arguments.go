package internal

import (
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"

	"github.com/ccoveille/go-safecast"
	"github.com/mr-tron/base58"
	"github.com/wavesplatform/gowaves/pkg/proto"
)

const (
	separator = ":"
)

type Argument interface {
	Type() ArgumentType
	SetFromString(string) error
	ToFunctionArgument() (proto.Argument, error)
}

// IntegerArgument structure represents the integer argument of function call and holds the integer value.
type IntegerArgument struct {
	val int
}

// NewIntegerArgument tries to build a new integer argument with a value parsed from the given string.
func NewIntegerArgument(v int) *IntegerArgument {
	return &IntegerArgument{val: v}
}

func (a *IntegerArgument) SetFromString(s string) error {
	var err error
	a.val, err = strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		return fmt.Errorf("invalid integer argument value %q: %w", s, err)
	}
	return nil
}

// Type returns the type of the arguments, always returns TypeInteger.
func (a *IntegerArgument) Type() ArgumentType {
	return TypeInteger
}

// Value function returns the int value of the argument.
func (a *IntegerArgument) Value() int {
	return a.val
}

func (a *IntegerArgument) ToFunctionArgument() (proto.Argument, error) {
	v, err := safecast.ToInt64(a.val)
	if err != nil {
		return nil, fmt.Errorf("failed to convert IntegerArgument to fucntion argument: %w", err)
	}
	return proto.NewIntegerArgument(v), nil
}

type BinaryArgument struct {
	val []byte
}

func NewBinaryArgument(b []byte) *BinaryArgument {
	return &BinaryArgument{val: b}
}

func (a *BinaryArgument) SetFromString(s string) error {
	var err error
	a.val, err = parseBinary(s)
	if err != nil {
		return fmt.Errorf("invalid binary argument value %q: %w", s, err)
	}
	return nil
}

func (a *BinaryArgument) Type() ArgumentType {
	return TypeBinary
}

func (a *BinaryArgument) ToFunctionArgument() (proto.Argument, error) {
	return &proto.BinaryArgument{Value: a.val}, nil
}

type StringArgument struct {
	val string
}

func NewStringArgument(s string) *StringArgument {
	return &StringArgument{val: s}
}

func (a *StringArgument) SetFromString(s string) error {
	a.val = s
	return nil
}

func (a *StringArgument) Type() ArgumentType {
	return TypeString
}

func (a *StringArgument) ToFunctionArgument() (proto.Argument, error) {
	return proto.NewStringArgument(a.val), nil
}

type BooleanArgument struct {
	val bool
}

func NewBooleanArgument(b bool) *BooleanArgument {
	return &BooleanArgument{val: b}
}

func (a *BooleanArgument) SetFromString(s string) error {
	var err error
	a.val, err = strconv.ParseBool(strings.TrimSpace(s))
	if err != nil {
		return fmt.Errorf("invalid boolean argument value %q: %w", s, err)
	}
	return nil
}

func (a *BooleanArgument) Type() ArgumentType {
	return TypeBoolean
}

func (a *BooleanArgument) ToFunctionArgument() (proto.Argument, error) {
	return &proto.BooleanArgument{Value: a.val}, nil
}

type ListArgumen struct {
	val []Argument
}

func NewListArgument(l []Argument) *ListArgumen {
	return &ListArgumen{val: l}
}

func (a *ListArgumen) SetFromString(s string) error {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "[")
	s = strings.TrimSuffix(s, "]")
	ss := strings.Split(s, ",")
	v := make([]Argument, 0, len(ss))
	for _, as := range ss {
		a, err := ParseArgument(as)
		if err != nil {
			return fmt.Errorf("invalid list argument value %q: %w", as, err)
		}
		v = append(v, a)
	}
	a.val = v
	return nil
}

func (a *ListArgumen) Type() ArgumentType {
	return TypeList
}

func (a *ListArgumen) ToFunctionArgument() (proto.Argument, error) {
	items := make([]proto.Argument, len(a.val))
	for i, v := range a.val {
		var err error
		items[i], err = v.ToFunctionArgument()
		if err != nil {
			return nil, fmt.Errorf("failed to convert item %d of ListArgument to funcion argument: %w", i, err)
		}
	}
	return &proto.ListArgument{Items: items}, nil
}

// ParseArgument function tries to build an argument from a given string.
// The string should be of two parts: the argument type and a value part separated by ":".
func ParseArgument(s string) (Argument, error) {
	t, v, ok := strings.Cut(s, separator)
	if !ok {
		return nil, fmt.Errorf("invalid argument string %q", s)
	}
	var arg Argument
	switch strings.ToLower(t) {
	case "i", "int", "integer":
		arg = new(IntegerArgument)
	case "b", "bin", "binary":
		arg = new(BinaryArgument)
	case "s", "str", "string":
		arg = new(StringArgument)
	case "bool", "boolean":
		arg = new(BooleanArgument)
	case "l", "lst", "list":
		arg = new(ListArgumen)
	default:
		return nil, fmt.Errorf("invalid argument type %q", t)
	}
	if err := arg.SetFromString(v); err != nil {
		return nil, err
	}
	return arg, nil
}

// ParseArguments creates slice of Arguments from slice of strings.
func ParseArguments(args []string) ([]Argument, error) {
	r := make([]Argument, len(args))
	for i, arg := range args {
		var err error
		r[i], err = ParseArgument(arg)
		if err != nil {
			return nil, fmt.Errorf("failed to parse arguments: %w", err)
		}
	}
	return r, nil
}

func isQuoted(s string) bool {
	if len(s) < 2 {
		return false
	}
	start, end := s[0], s[len(s)-1]
	switch start {
	case '"', '\'', '`':
		return end == start
	default:
		return false
	}
}

func safeUnquote(s string) string {
	s = strings.TrimSpace(s)
	if unq, err := strconv.Unquote(s); err == nil {
		return unq
	}
	if unq, err := strconv.Unquote(`"` + s + `"`); err == nil {
		return unq
	}
	return s
}

func parseBinary(s string) ([]byte, error) {
	if b, err := fromBase16(s); err == nil {
		return b, nil
	}
	if b, err := fromBase58(s); err == nil {
		return b, nil
	}
	if b, err := fromBase64(s); err == nil {
		return b, nil
	}
	return nil, fmt.Errorf("invalid binary argument value %q", s)
}

func fromBase16(s string) ([]byte, error) {
	const prefix = "base16:"
	s = strings.TrimPrefix(strings.TrimSpace(s), "base16:")
	return hex.DecodeString(s)
}

func fromBase58(s string) ([]byte, error) {
	const prefix = "base58:"
	s = strings.TrimPrefix(strings.TrimSpace(s), prefix)
	if len(s) == 0 { // Base58 decoder treats empty string as an error, but we converts it to empty bytes slice.
		return []byte{}, nil
	}
	return base58.Decode(s)
}

func fromBase64(s string) ([]byte, error) {
	const prefix = "base64:"
	s = strings.TrimPrefix(strings.TrimSpace(s), prefix)
	return base64.StdEncoding.DecodeString(s)
}
