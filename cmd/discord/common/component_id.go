package common

import "strings"

// ComponentID is what a button or a menu does. Its custom id can have arguments after it.
type ComponentID string

const componentIDSeparator = "#"

func (id ComponentID) With(args ...string) string {
	return strings.Join(append([]string{string(id)}, args...), componentIDSeparator)
}

func (id ComponentID) Matches(customID string) bool {
	action, _, _ := strings.Cut(customID, componentIDSeparator)
	return action == string(id)
}

// ComponentArg returns an argument of a custom id, or an empty string if it has fewer.
func ComponentArg(customID string, index int) string {
	parts := strings.Split(customID, componentIDSeparator)
	if index+1 >= len(parts) {
		return ""
	}
	return parts[index+1]
}
