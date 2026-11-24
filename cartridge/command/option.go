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

func MkOptParam(required bool, names ...string) OptionParam {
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

func MkOpt(name string, description string, params ...OptionParam) (Option, error) {
	op := Option{}

	if len(name) < 2 {
		return op, errors.New("Option name must be at least 2 of length, " + name)
	}
	op.Names = append(op.Names, fmt.Sprintf("--%s", name))
	op.Names = append(op.Names, fmt.Sprintf("-%c", name[0]))
	op.Description = description
	op.Params = append(op.Params, params...)
	return op, nil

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

func GetOption(name string, options []Option) (Option, error) {
	i := slices.IndexFunc(options, func(o Option) bool {
		return slices.Contains(o.Names, name)
	})
	if i == -1 {
		return Option{}, errors.New("Do not find " + name + " option")
	}
	return options[i], nil
}

func GetFirstOfOption(name string, options []Option) (string, error) {
	out, err := GetOption(name, options)
	if err != nil {
		return "", err
	}
	if len(out.Given) > 1 {
		return "", errors.New("Cannot find param for " + name)
	}
	return out.Given[0], nil
}
