package command

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

type OptionParam struct {
	Names    []string
	Required bool
}

func MakeOptionParam(required bool, names ...string) OptionParam {
	return OptionParam{Required: required, Names: names}
}

func (o *OptionParam) Print() {
	if len(o.Names) == 0 {
		return
	}

	var sb strings.Builder

	if !o.Required {
		sb.WriteRune('[')
	}
	sb.WriteString(o.Names[0])
	for _, name := range o.Names[1:] {
		fmt.Fprintf(&sb, "|%s", name)
	}
	if !o.Required {
		sb.WriteRune(']')
	}

	fmt.Print(sb.String())
}

type Option struct {

	// Information
	Names       []string
	Params      []OptionParam
	Description string

	// by user
	Used  bool
	Given []string
}

func (op *Option) Print() {

	fmt.Printf("\t%s", op.Names[0])
	for _, name := range op.Names[1:] {
		fmt.Printf(", %s", name)
	}
	fmt.Print(" ")
	for _, param := range op.Params {
		param.Print()
		fmt.Print(" ")
	}
	fmt.Printf(": %s\n", op.Description)
}

func FindOption(name string, options []Option) (Option, error) {
	i := slices.IndexFunc(options, func(o Option) bool {
		return slices.Contains(o.Names, name)
	})
	if i == -1 {
		return Option{}, errors.New("Do not find " + name + " option")
	}
	return options[i], nil
}
