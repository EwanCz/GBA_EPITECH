package gbaheader

import (
	"fmt"
	"strings"
)

func indent(depth int) string {
	return strings.Repeat("| ", depth)
}

func PrintHdrGroupName(value string, depth int) {
	fmt.Printf("%s%s:\n", indent(depth), value)
}

func PrintHdrBoolean(name string, value bool, depth int) {
	fmt.Printf("%s--> %s: %t\n", indent(depth), name, value)
}

func PrintHdrHexa(name string, value byte, depth int) {
	fmt.Printf("%s--> %s: %#.2x\n", indent(depth), name, value)
}

func PrintHdrString(name string, value string, depth int) {
	fmt.Printf("%s--> %s: %s\n", indent(depth), name, value)
}
