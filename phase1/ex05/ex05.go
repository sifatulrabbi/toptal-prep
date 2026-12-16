package ex05

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"slices"
	"strings"
)

/*
   "id": 1,
   "title": "Rivers of Glass",
   "author": "Mira Okafor",
   "year": 2011,
   "pages": 320,
   "rating": 4.2,
   "tags": [
     "fiction",
     "drama"
   ],
   "isbn": "978-1-4028-0001-1"
*/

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

type Tag struct {
	Name string
	Freq int
}

func solve(path string) string {
	f, err := os.ReadFile(path)
	if err != nil {
		log.Fatalln(err)
	}

	var bookList []Book
	if err := json.Unmarshal(f, &bookList); err != nil {
		log.Fatalln("failed to unmarshal the JSON data.", err)
	}

	after2025Books := []Book{}
	tags := map[string]int{}
	authorBooksMap := map[string][]Book{}
	for _, v := range bookList {
		if v.Year > 2015 {
			after2025Books = append(after2025Books, v)
		}
		authorBooksMap[v.Author] = append(authorBooksMap[v.Author], v)

		for _, t := range v.Tags {
			tags[t]++
		}
	}

	output := fmt.Sprintf("books: %d\n", len(bookList))

	slices.SortFunc(after2025Books, func(a, b Book) int {
		if a.Year > b.Year {
			return 1
		} else if a.Year < b.Year {
			return -1
		} else {
			return 0
		}
	})
	slices.SortFunc(after2025Books, func(a, b Book) int {
		if a.Year != b.Year {
			return 0
		}
		return strings.Compare(strings.ToLower(a.Title), strings.ToLower(b.Title))
	})
	output = output + "after 2015:\n"
	for _, b := range after2025Books {
		output = output + fmt.Sprintf("  %d %s\n", b.Year, b.Title)
	}

	authorRatings := []AuthorRating{}
	for a, books := range authorBooksMap {
		if len(books) < 2 {
			continue
		}

		var totalRating float32
		for _, b := range books {
			totalRating += b.Rating
		}
		avgRating := totalRating / float32(len(books))
		authorRatings = append(authorRatings, AuthorRating{a, avgRating})
	}

	slices.SortFunc(authorRatings, func(a, b AuthorRating) int {
		if a.Rating > b.Rating {
			return -1
		} else if a.Rating < b.Rating {
			return 1
		} else {
			return 0
		}
	})
	slices.SortFunc(authorRatings, func(a, b AuthorRating) int {
		if a.Rating != b.Rating {
			return 0
		}
		return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})

	output = output + "authors with 2+ books:\n"
	for _, v := range authorRatings {
		output = output + fmt.Sprintf("  %s %.2f\n", v.Name, v.Rating)
	}

	tagsList := []Tag{}
	for t, f := range tags {
		tagsList = append(tagsList, Tag{t, f})
	}
	slices.SortFunc(tagsList, func(a, b Tag) int {
		return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})

	output = output + "tags:"
	for _, t := range tagsList {
		output = output + fmt.Sprintf("\n  %s %d", t.Name, t.Freq)
	}

	return output
}
