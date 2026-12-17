package ex08

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"
	"time"
)

const timeFormat = "2006-01-02 15:04"

type Event struct {
	Name     string     `json:"name"`
	Start    CustomDate `json:"start"`
	Duration Duration   `json:"duration"`
}

type CustomDate struct{ time.Time }

func (d *CustomDate) UnmarshalJSON(b []byte) error {
	s := strings.Trim(string(b), `"`)
	if s == "nil" || s == "" {
		return nil
	}

	// 1 2 3 4 5 6 7
	// m d h m s y tz

	t, err := time.Parse(timeFormat, s)
	if err != nil {
		return err
	}
	(*d).Time = t
	return nil
}

type Duration time.Duration

func (d *Duration) UnmarshalJSON(b []byte) error {
	s := strings.Trim(string(b), `"`)
	if s == "nil" || s == "" {
		return nil
	}
	dur, err := time.ParseDuration(s)
	if err != nil {
		return err
	}

	*d = Duration(dur)
	return nil
}

func solve(path string) string {
	f, err := os.ReadFile(path)
	if err != nil {
		log.Fatalln(err)
	}

	var events []Event
	if err = json.Unmarshal(f, &events); err != nil {
		log.Fatalln(err)
	}
	var totalDuration time.Duration
	var longest time.Duration
	var longestEvent Event

	output := []string{}
	for _, e := range events {
		endTime := e.Start.Add(time.Duration(e.Duration))
		dur := endTime.Sub(e.Start.Time)

		totalDuration += dur
		if longest < dur {
			longest = dur
			longestEvent = e
		}

		output = append(output, fmt.Sprintf("%s: %s -> %s (%s)",
			e.Name,
			e.Start.Format(timeFormat),
			endTime.Format(timeFormat),
			e.Start.Weekday()))
	}

	output = append(output, fmt.Sprintf("total: %s", totalDuration))
	output = append(output, fmt.Sprintf("longest: %s (%s)",
		longestEvent.Name, longest))

	return strings.Join(output, "\n")
}
