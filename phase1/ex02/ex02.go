package ex02

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

func solve(path string, stdout, stderr io.Writer) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}

	numbers := []int{}
	sc := bufio.NewScanner(f)
	lineIdx := 0
	for sc.Scan() {
		lineIdx++
		line := strings.TrimSpace(sc.Text())

		if line == "" {
			continue
		}

		num, ok := getDecimal(line)
		if !ok {
			if _, err = fmt.Fprintf(stderr, "line %d: \"%s\"\n", lineIdx, line); err != nil {
				return err
			}
		} else {
			numbers = append(numbers, num)
		}
	}

	if err = sc.Err(); err != nil {
		return err
	}

	for i := 0; i < len(numbers)-1; i++ {
		for j := i + 1; j < len(numbers); j++ {
			if numbers[i] > numbers[j] {
				numbers[i], numbers[j] = numbers[j], numbers[i]
			}
		}
	}

	minNum := numbers[0]
	maxNum := numbers[len(numbers)-1]
	sum := 0

	for i := 0; i < len(numbers); i++ {
		v := numbers[i]
		sum += v
	}

	mean := float32(sum) / float32(len(numbers))
	var median float32

	mid := len(numbers) / 2
	if len(numbers)%2 == 0 {
		median = (float32(numbers[mid-1]) + float32(numbers[mid])) / 2
	} else {
		median = float32(numbers[mid])
	}

	if _, err = fmt.Fprintf(stdout, "count: %d\nsum: %d\nmin: %d\nmax: %d\nmean: %.2f\nmedian: %.1f\n",
		len(numbers), sum, minNum, maxNum, mean, float32(median)); err != nil {
		return err
	}

	return err
}

func getDecimal(str string) (int, bool) {
	num, err := strconv.ParseInt(str, 10, 32)
	// ignoring the range error for now
	return int(num), err == nil
}
