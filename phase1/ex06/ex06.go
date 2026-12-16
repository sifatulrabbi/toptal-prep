package ex06

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

type Person struct {
	Name       string   `json:"name"`
	Email      *string  `json:"email"`
	Age        *int     `json:"age"`
	Newsletter *bool    `json:"newsletter"`
	Address    *Address `json:"address"`
}

type Address struct {
	Country string  `json:"country"`
	City    *string `json:"city"`
}

func solve(path string) string {
	f, err := os.Open(path)
	if err != nil {
		log.Fatalln(err)
	}
	defer f.Close()

	dec := json.NewDecoder(f)
	if _, err = dec.Token(); err != nil {
		log.Fatalln(err)
	}

	var persons []Person
	for dec.More() {
		var person Person
		if err = dec.Decode(&person); err != nil {
			log.Fatalln(err)
		} else {
			persons = append(persons, person)
		}
	}

	lines := []string{}
	for _, p := range persons {
		lines = append(lines, formatPerson(p))
	}

	return strings.Join(lines, "\n")
}

func strOr(s *string, def string) string {
	if s == nil || *s == "" {
		return def
	}
	return *s
}

func formatPerson(p Person) string {
	email := strOr(p.Email, "n/a")

	age := "unknown"
	if p.Age != nil {
		age = strconv.Itoa(*p.Age)
	}

	city := "n/a"
	if p.Address != nil {
		city = strOr(p.Address.City, "n/a")
	}

	newsletter := "unset"
	if p.Newsletter != nil {
		if *p.Newsletter {
			newsletter = "yes"
		} else {
			newsletter = "no"
		}
	}

	return fmt.Sprintf("%s | %s | %s | %s | newsletter: %s", p.Name, email, age, city, newsletter)
}
