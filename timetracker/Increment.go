package timetracker

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

func Increment(time string) (string, error) {
	errMsg := "invalid time format"

	splitAndGetNum := func(content, unit string) (int64, string, error) {
		temp := strings.SplitN(content, unit, 2)
		result, err := strconv.ParseInt(temp[0], 10, 64)
		if err != nil {
			return 0, "", errors.New(errMsg)
		}
		return result, temp[1], nil
	}

	hours, rest, err := splitAndGetNum(time, "h")
	if err != nil {
		return time, err
	}

	mins, rest, err := splitAndGetNum(rest, "m")
	if err != nil {
		return time, err
	}

	secs, rest, err := splitAndGetNum(rest, "s")
	if err != nil {
		return time, err
	}

	if rest != "\n" {
		return time, errors.New(errMsg)
	}

	secs++
	if secs >= 60 {
		mins++
		secs = 0
		if mins >= 60 {
			hours++
			mins = 0
		}
	}

	return fmt.Sprintf("%dh%dm%ds\n", hours, mins, secs), nil
}
