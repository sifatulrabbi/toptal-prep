package ex01

import (
	"fmt"
	"log"
	"os"
	"strings"
)

type wordCount struct {
	w string
	c int
}

func solve(path string) [5]wordCount {
	f, err := os.ReadFile(path)
	if err != nil {
		log.Fatalln(err)
	}

	tbl := map[string]int{}
	part := []byte{}
	for _, c := range f {
		if isWord(c) {
			part = append(part, c)
		} else if len(part) > 0 {
			word := strings.ToLower(string(part))
			tbl[word]++
			part = part[:0]
		}
	}

	top5 := [5]wordCount{}
	for w, c := range tbl {
		rearrange(&top5, wordCount{w, c})
	}

	fmt.Println(top5)
	return top5
}

func rearrange(arr *[5]wordCount, v wordCount) {
	for i := 0; i < 5; i++ {
		if isBetter(arr[i], v) {
			insertAt(arr, i, v)
			break
		}
	}
}

func insertAt(arr *[5]wordCount, i int, v wordCount) {
	copy(arr[i+1:], arr[i:5-1])
	arr[i] = v
}

// If a is better than b
func isBetter(a, b wordCount) bool {
	return (a.c == 0 || a.c < b.c)
}

func isWord(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}
