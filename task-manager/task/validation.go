package task

import (
	"errors"
	"strings"
)

func validateTitle(title string) error {
	str := strings.TrimSpace(title)

	if len(str) == 0 {
		return errors.New("Title cannot be empty")
	}

	return nil
}

func validatePriority(priority string) error {
	if priority != PriorityHigh && priority != PriorityMedium && priority != PriorityLow {
		return errors.New("invalid priority")
	}

	return nil
}
