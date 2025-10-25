package internal

//go:generate enumer -type ArgumentType -trimprefix Type -text -output argumenttype_string.go

// ArgumentType is a type of function call argument.
// Possible types:
//   - TypeInteger: The integer argument.
//   - TypeBinary: The binary argument.
//   - TypeString: The string argument.
//   - TypeBoolean: The boolean argument.
//   - TypeList: The argument of a list type.
type ArgumentType int

const (
	TypeInteger ArgumentType = iota
	TypeBinary
	TypeString
	TypeBoolean
	TypeList
)
