package internal_test

import (
	"fmt"
	"testing"

	"github.com/alexeykiselev/waves-invoker/internal"
	"github.com/stretchr/testify/assert"
)

func TestIntegerArgument_SetFromString(t *testing.T) {
	for i, test := range []struct {
		str  string
		fail bool
		arg  *internal.IntegerArgument
	}{
		{"0", false, internal.NewIntegerArgument(0)},
		{"123456", false, internal.NewIntegerArgument(123456)},
		{" 123456 ", false, internal.NewIntegerArgument(123456)},
		{"xy123456z", true, nil},
		{"", true, nil},
	} {
		t.Run(fmt.Sprintf("%d", i+1), func(t *testing.T) {
			arg := new(internal.IntegerArgument)
			err := arg.SetFromString(test.str)
			if test.fail {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, test.arg, arg)
			}
		})
	}
}

func TestBinaryArgument_SetFromString(t *testing.T) {
	for i, test := range []struct {
		str  string
		fail bool
		arg  *internal.BinaryArgument
	}{
		{"", false, internal.NewBinaryArgument([]byte{})},
		{"base16:", false, internal.NewBinaryArgument([]byte{})},
		{"base58:", false, internal.NewBinaryArgument([]byte{})},
		{"base64:", false, internal.NewBinaryArgument([]byte{})},
		{"cafebebe", false, internal.NewBinaryArgument([]byte{0xca, 0xfe, 0xbe, 0xbe})},
		{"base16:cafebebe", false, internal.NewBinaryArgument([]byte{0xca, 0xfe, 0xbe, 0xbe})},
		{"6Bx4m3", false, internal.NewBinaryArgument([]byte{0xca, 0xfe, 0xbe, 0xbe})},
		{"base58:6Bx4m3", false, internal.NewBinaryArgument([]byte{0xca, 0xfe, 0xbe, 0xbe})},
		{"yv6+vg==", false, internal.NewBinaryArgument([]byte{0xca, 0xfe, 0xbe, 0xbe})},
		{"base64:yv6+vg==", false, internal.NewBinaryArgument([]byte{0xca, 0xfe, 0xbe, 0xbe})},
		{"BAD_VALUE", true, nil},
		{"base16:BAD_VALUE", true, nil},
		{"base58:BAD_VALUE", true, nil},
		{"base64:BAD_VALUE", true, nil},
	} {
		t.Run(fmt.Sprintf("%d", i+1), func(t *testing.T) {
			arg := new(internal.BinaryArgument)
			err := arg.SetFromString(test.str)
			if test.fail {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, test.arg, arg)
			}
		})
	}
}

func TestStringArgument_SetFromString(t *testing.T) {
	for i, test := range []struct {
		str  string
		fail bool
		arg  *internal.StringArgument
	}{
		{"", false, internal.NewStringArgument("")},
		{"xyz", false, internal.NewStringArgument("xyz")},
		{"abc def", false, internal.NewStringArgument("abc def")},
		{" abc def ", false, internal.NewStringArgument(" abc def ")},
		{"Hello, 世界", false, internal.NewStringArgument("Hello, 世界")},
	} {
		t.Run(fmt.Sprintf("%d", i+1), func(t *testing.T) {
			arg := new(internal.StringArgument)
			err := arg.SetFromString(test.str)
			if test.fail {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, test.arg, arg)
			}
		})
	}
}

func TestBooleanArgument_SetFromString(t *testing.T) {
	for i, test := range []struct {
		str  string
		fail bool
		arg  *internal.BooleanArgument
	}{
		{"true", false, internal.NewBooleanArgument(true)},
		{"false", false, internal.NewBooleanArgument(false)},
		{"T", false, internal.NewBooleanArgument(true)},
		{"F", false, internal.NewBooleanArgument(false)},
		{"1", false, internal.NewBooleanArgument(true)},
		{"0", false, internal.NewBooleanArgument(false)},
		{"", true, nil},
		{"xyz", true, nil},
		{"1234", true, nil},
	} {
		t.Run(fmt.Sprintf("%d", i+1), func(t *testing.T) {
			arg := new(internal.BooleanArgument)
			err := arg.SetFromString(test.str)
			if test.fail {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, test.arg, arg)
			}
		})
	}
}

func TestParseArgument(t *testing.T) {
	for i, test := range []struct {
		str  string
		fail bool
		arg  internal.Argument
	}{
		{"int:12345", false, internal.NewIntegerArgument(12345)},
		{"i:7890", false, internal.NewIntegerArgument(7890)},
		{"integer:0", false, internal.NewIntegerArgument(0)},
		{"i:  7890\n ", false, internal.NewIntegerArgument(7890)},

		{"b:cafebebe", false, internal.NewBinaryArgument([]byte{0xca, 0xfe, 0xbe, 0xbe})},
		{"bin:base16:cafebebe", false, internal.NewBinaryArgument([]byte{0xca, 0xfe, 0xbe, 0xbe})},
		{"binary:6Bx4m3", false, internal.NewBinaryArgument([]byte{0xca, 0xfe, 0xbe, 0xbe})},
		{"B:base58:6Bx4m3", false, internal.NewBinaryArgument([]byte{0xca, 0xfe, 0xbe, 0xbe})},
		{"Bin:yv6+vg==", false, internal.NewBinaryArgument([]byte{0xca, 0xfe, 0xbe, 0xbe})},
		{"bInArY:base64:yv6+vg==", false, internal.NewBinaryArgument([]byte{0xca, 0xfe, 0xbe, 0xbe})},
		{"b:\tbase58:6Bx4m3 ", false, internal.NewBinaryArgument([]byte{0xca, 0xfe, 0xbe, 0xbe})},

		{"s:xyz:abc", false, internal.NewStringArgument("xyz:abc")},
		{"str: xyz  ", false, internal.NewStringArgument(" xyz  ")},
		{"string:xyz", false, internal.NewStringArgument("xyz")},
		{"S:  xyz abc  ", false, internal.NewStringArgument("  xyz abc  ")},
		{"sTr: xyz  ", false, internal.NewStringArgument(" xyz  ")},
		{"String:Hello, 世界", false, internal.NewStringArgument("Hello, 世界")},

		{"bool:true", false, internal.NewBooleanArgument(true)},
		{"bool:F", false, internal.NewBooleanArgument(false)},
		{"boolean:1", false, internal.NewBooleanArgument(true)},
		{"bool: True", false, internal.NewBooleanArgument(true)},

		{"xxx:134", true, nil},
		{":134", true, nil},
		{" :134", true, nil},
	} {
		t.Run(fmt.Sprintf("%d", i+1), func(t *testing.T) {
			arg, err := internal.ParseArgument(test.str)
			if test.fail {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, test.arg, arg)
			}
		})
	}
}

func TestListArgument_SetFromString(t *testing.T) {
	for i, test := range []struct {
		str  string
		fail bool
		arg  *internal.ListArgumen
	}{
		{"[bool:true]", false, internal.NewListArgument([]internal.Argument{internal.NewBooleanArgument(true)})},
		{"", true, nil},
		{"xyz", true, nil},
		{"1234", true, nil},
	} {
		t.Run(fmt.Sprintf("%d", i+1), func(t *testing.T) {
			arg := new(internal.ListArgumen)
			err := arg.SetFromString(test.str)
			if test.fail {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, test.arg, arg)
			}
		})
	}
}
