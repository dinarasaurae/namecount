package core

import (
	"strconv"
	"strings"
)

func ParseOutputLine(line string) (Entry, bool) {
	idx := strings.LastIndex(line, ":")
	if idx < 0 {
		return Entry{}, false
	}

	count, err := strconv.ParseUint(line[idx+1:], 10, 64)
	if err != nil {
		return Entry{}, false
	}

	return Entry{
		Name:  line[:idx],
		Count: count,
	}, true
}
