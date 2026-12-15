package ex03

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"maps"
	"os"
	"slices"
	"strings"
)

func solve(paths [2]string, stdout io.Writer) {
	allFileAEmails, err := readAndParseEmails(paths[0])
	if err != nil {
		log.Fatalln(err)
	}

	allFileBEmails, err := readAndParseEmails(paths[1])
	if err != nil {
		log.Fatalln(err)
	}

	duplicates := []string{}
	output := "only a:"

	for _, e := range slices.Sorted(maps.Keys(allFileAEmails)) {
		if _, ok := allFileBEmails[e]; ok {
			duplicates = append(duplicates, e)
			delete(allFileBEmails, e)
			continue
		}
		output += "\n  " + e
	}

	output += "\nonly b:"
	for _, e := range slices.Sorted(maps.Keys(allFileBEmails)) {
		output += "\n  " + e
	}

	for i := len(duplicates) - 1; i >= 0; i-- {
		output = "  " + duplicates[i] + "\n" + output
	}
	output = "both:\n" + output

	if _, err := fmt.Fprintf(stdout, "%s\n", output); err != nil {
		log.Fatalln(err)
	}
}

func readAndParseEmails(path string) (map[string]bool, error) {
	emails := map[string]bool{}
	f, err := os.Open(path)
	if err != nil {
		return emails, err
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.ToLower(strings.TrimSpace(sc.Text()))
		if line == "" {
			continue
		}
		emails[line] = true
	}
	return emails, sc.Err()
}
