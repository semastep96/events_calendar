package validations

import (
	"regexp"
)

func ValidateTitle(title string) bool {
	pattern := "^[a-zA-Zа-яА-ЯёЁ0-9 ,\\.:)(\"']{3,100}$"
	matched, err := regexp.MatchString(pattern, title)
	if err != nil {
		return false
	}
	return matched
}

func ValidateMessage(msg string) bool {
	pattern := "^.{5,100}$"
	matched, err := regexp.MatchString(pattern, msg)
	if err != nil {
		return false
	}
	return matched
}
