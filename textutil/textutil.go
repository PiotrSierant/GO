package textutil

import "strings"

func Shout(name string) string {
	return strings.ToUpper(name) + "!"
}

func Initials(firstName, lastName string) string {
	if firstName == "" || lastName == "" {
		return ""
	}
	return strings.ToUpper(string(firstName[0]) + string(lastName[0]))
}
