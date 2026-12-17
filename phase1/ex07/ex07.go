// Package ex07
package ex07

import (
	"bytes"
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type Book struct {
	ID     int      `json:"id"`
	Title  string   `json:"title"`
	Author string   `json:"author"`
	Year   int      `json:"year"`
	Pages  int      `json:"pages"`
	Rating float32  `json:"rating"`
	Tags   []string `json:"tags"`
	ISBN   string   `json:"isbn"`
}

type AuthorRating struct {
	Name   string
	Rating float32
}

type BookList struct {
	Source      string        `json:"source"`
	Total       int           `json:"total"`
	ByDecade    []Publication `json:"by_decade"`
	MissingISBN []string      `json:"missing_isbn"`
	OutOfPrint  []string      `json:"out_of_print"`
}

type Publication struct {
	Decade int      `json:"decade"`
	Count  int      `json:"count"`
	Titles []string `json:"titles"`
}

func solve(path string) string {
	// Phase 1: read the books list and then prepare the data
	f, err := os.ReadFile(path)
	if err != nil {
		log.Fatalln(err)
	}

	var books []Book
	if err = json.Unmarshal(f, &books); err != nil {
		log.Fatalln(err)
	}

	bookList := BookList{}
	decadeTitleMap := map[int][]string{}
	missingIsbn := []string{}

	for _, b := range books {
		decade := getDecade(b.Year)
		decadeTitleMap[decade] = append(decadeTitleMap[decade], b.Title)
		if b.ISBN == "" {
			missingIsbn = append(missingIsbn, b.Title)
		}
	}

	slices.SortFunc(missingIsbn, func(a, b string) int { return strings.Compare(a, b) })

	for decade, titles := range decadeTitleMap {
		slices.SortFunc(titles, func(a, b string) int { return strings.Compare(a, b) })
		bookList.ByDecade = append(bookList.ByDecade, Publication{decade, len(titles), titles})
	}
	bookList.Total = len(books)
	bookList.Source = filepath.Base(path)
	bookList.MissingISBN = missingIsbn
	bookList.OutOfPrint = []string{}

	slices.SortFunc(bookList.ByDecade, func(a, b Publication) int {
		if a.Decade > b.Decade {
			return 1
		} else if a.Decade < b.Decade {
			return -1
		} else {
			return 0
		}
	})

	fakeFile := bytes.Buffer{}
	enc := json.NewEncoder(&fakeFile)
	enc.SetIndent("", "  ")
	if err = enc.Encode(bookList); err != nil {
		log.Fatalln(err)
	}

	return fakeFile.String()
}

func getDecade(year int) int {
	remainder := year % 10
	if remainder != 0 {
		return year - remainder
	}
	return year
}
