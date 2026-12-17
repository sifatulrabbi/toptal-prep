// Package ex09
package ex09

import (
	"errors"
	"slices"
	"strconv"
	"strings"
)

var (
	ErrEmpty   = errors.New("empty input")
	ErrInvalid = errors.New("invalid amount")
)

func parseAmount(s string) (int64, error) {
	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, ",", "")
	if s == "" {
		return 0, ErrEmpty
	}
	splitted := strings.Split(s, ".")

	if len(splitted) > 2 {
		return 0, ErrInvalid
	}
	if len(splitted[0]) < 1 {
		return 0, ErrInvalid
	}

	numBytes, err := parseFirstPart(splitted[0])
	if err != nil {
		return 0, err
	}

	var part2 []byte
	if len(splitted) == 2 {
		if len(splitted[1]) < 1 {
			return 0, ErrInvalid
		}

		part2, err = parseSecondPart(splitted[1])
		if err != nil {
			return 0, err
		}
	} else {
		part2 = []byte{'0', '0'}
	}

	numBytes = append(numBytes, part2...)
	num, err := strconv.ParseInt(string(numBytes), 10, 64)
	if err != nil {
		return 0, ErrInvalid
	}

	return num, nil
}

func readNumbers(s []byte) ([]byte, error) {
	num := []byte{}
	for _, v := range s {
		if '0' <= v && v <= '9' {
			// every numbers get tracked
			num = append(num, v)
		} else {
			// anything else means invalid input
			return nil, ErrInvalid
		}
	}
	return num, nil
}

func parseFirstPart(s string) ([]byte, error) {
	b := []byte(s)
	final := []byte{}

	if slices.Contains([]byte{'+', '-', '$'}, b[0]) {
		if b[0] == '-' {
			final = append(final, '-')
		}
		b = b[1:]

		if len(b) < 1 {
			return final, ErrInvalid
		}
		if b[0] == '$' {
			b = b[1:]
		}

		if len(b) < 1 {
			return final, ErrInvalid
		}
	}

	num, err := readNumbers(b)
	final = append(final, num...)

	return final, err
}

func parseSecondPart(s string) ([]byte, error) {
	part, err := readNumbers([]byte(s))
	if len(part) > 2 {
		return nil, ErrInvalid
	} else if len(part) < 2 {
		for i := 0; i < 2-len(part); i++ {
			part = append(part, '0')
		}
	}
	return part, err
}
