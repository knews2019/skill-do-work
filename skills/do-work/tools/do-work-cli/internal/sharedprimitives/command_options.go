package sharedprimitives

import (
	"fmt"
	"slices"
	"strings"
)

// OptionNames lists the long options one command accepts. Everything else is refused, also a
// positional argument that is left over.
type OptionNames struct {
	Once       []string // takes a value and may be given once
	Repeatable []string // takes a value and may be given any number of times
	Flags      []string // takes no value and may be given once
	Trailing   bool     // "--" ends the options and hands over the rest
}

// ParsedOptions holds the options of one command line.
type ParsedOptions struct {
	values map[string][]string
	// TrailingSeen reports a "--", also when no argument follows it.
	TrailingSeen bool
	Trailing     []string
}

// Value returns the last value given for name, or "" when the option is absent.
func (parsed ParsedOptions) Value(name string) string {
	if values := parsed.values[name]; len(values) > 0 {
		return values[len(values)-1]
	}
	return ""
}

// Values returns every value given for name in order.
func (parsed ParsedOptions) Values(name string) []string { return parsed.values[name] }

// Given reports whether the option or flag is on the command line.
func (parsed ParsedOptions) Given(name string) bool { return len(parsed.values[name]) > 0 }

// ParseOptions reads "--name value" and "--name=value". A blank value is an error and never the
// same as an absent option: a caller whose variable is empty would otherwise get the default, for
// example a check of HEAD in place of the revision it meant.
func ParseOptions(arguments []string, names OptionNames) (ParsedOptions, error) {
	parsed := ParsedOptions{values: map[string][]string{}}
	for index := 0; index < len(arguments); index++ {
		argument := arguments[index]
		if argument == "--" && names.Trailing {
			parsed.TrailingSeen = true
			parsed.Trailing = append([]string(nil), arguments[index+1:]...)
			break
		}
		name, value, hasInlineValue := strings.Cut(argument, "=")
		isFlag := !hasInlineValue && slices.Contains(names.Flags, name)
		isRepeatable := slices.Contains(names.Repeatable, name)
		if !isFlag && !isRepeatable && !slices.Contains(names.Once, name) {
			return parsed, fmt.Errorf("unknown option %s", argument)
		}
		if !isRepeatable && parsed.Given(name) {
			return parsed, fmt.Errorf("%s may be supplied only once", name)
		}
		if !isFlag {
			if !hasInlineValue {
				index++
				if index < len(arguments) {
					value = arguments[index]
				}
			}
			if strings.TrimSpace(value) == "" {
				return parsed, fmt.Errorf("%s requires a value", name)
			}
		}
		parsed.values[name] = append(parsed.values[name], value)
	}
	return parsed, nil
}
