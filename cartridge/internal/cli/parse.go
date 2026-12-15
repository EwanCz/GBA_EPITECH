package cli

import (
	"errors"
	"slices"
	"strings"
)

func validOption(given_name string, options []Option) (int, bool) {
	for i := range options {
		if slices.Contains(options[i].Names, given_name) {
			options[i].Used = true
			return i, true
		}
	}
	return -1, false
}

func Parse(args []string, options []Option) ([]string, error) {
	args_len := len(args)
	next := []string{}
	i := 0

	for ; i < args_len && strings.HasPrefix(args[i], "-"); i++ {
		if args[i] == "--" {
			i++
			break
		}
		pos, valid := validOption(args[i], options)
		if !valid {
			return nil, errors.New("Option " + args[i] + " do not exist")
		}
		end := slices.IndexFunc(args[i+1:], func(a string) bool { return strings.HasPrefix(a, "-") })
		if end == -1 {
			end = len(args) - (i + 1)
		}
		options[pos].Given = append(options[pos].Given, args[i+1:i+1+end]...)
		i += end
	}

	if i == args_len {
		return next, nil
	}
	for ; i < args_len; i++ {
		if args[i] == "" {
			continue
		}
		next = append(next, args[i])
	}
	return next, nil
}
