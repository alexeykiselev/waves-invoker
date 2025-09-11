package internal

import "strings"

type Args []string

func (a *Args) String() string {
	return strings.Join(*a, ", ")
}

func (a *Args) Set(value string) error {
	*a = append(*a, value)
	return nil
}

type Payments []string

func (p *Payments) String() string {
	return strings.Join(*p, ", ")
}

func (p *Payments) Set(value string) error {
	*p = append(*p, value)
	return nil
}
