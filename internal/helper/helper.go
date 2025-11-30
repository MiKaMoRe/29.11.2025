package helper

import (
	"fmt"
	"regexp"
	"strconv"
)

func IsValidByRegexp(value string, pattern string) (bool, error) {
	re, err := regexp.Compile(pattern)
	if err != nil {
		return false, err
	}

	return re.Match([]byte(value)), nil
}

func SliceOfStringsToInts(strings []string) ([]int, error) {
	ints := make([]int, len(strings))

	for i, str := range strings {
		val, err := strconv.Atoi(str)
		if err != nil {
			return nil, fmt.Errorf("invalid integer string: %v", err)
		}
		ints[i] = val
	}

	return ints, nil
}
