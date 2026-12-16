package ex04

import (
	"fmt"
	"slices"
	"strings"
)

/*
| Name | Dept | Salary |
| --- | --- | --- |
| Rahim | Engineering | 95000 |
| Karim | Engineering | 120000 |
| Sadia | Design | 88000 |
| Tania | Engineering | 120000 |
| Imran | Sales | 70000 |
| Nabila | Design | 88000 |
| Farhan | Sales | 82000 |
| Ayesha | Engineering | 95000 |
*/

type employee struct {
	name   string
	dept   string
	salary int
}

var data = []employee{
	{"Rahim", "Engineering", 95000},
	{"Karim", "Engineering", 120000},
	{"Sadia", "Design", 88000},
	{"Tania", "Engineering", 120000},
	{"Imran", "Sales", 70000},
	{"Nabila", "Design", 88000},
	{"Farhan", "Sales", 82000},
	{"Ayesha", "Engineering", 95000},
}

func solve() string {
	slices.SortFunc(data, func(a, b employee) int {
		return strings.Compare(strings.ToLower(a.dept), strings.ToLower(b.dept))
	})

	slices.SortFunc(data, func(a, b employee) int {
		if a.dept != b.dept {
			return 0
		}
		if a.salary > b.salary {
			return -1
		} else if a.salary < b.salary {
			return 1
		} else {
			return 0
		}
	})

	slices.SortFunc(data, func(a, b employee) int {
		if a.salary != b.salary {
			return 0
		}
		return strings.Compare(strings.ToLower(a.name), strings.ToLower(b.name))
	})

	output := ""
	for _, v := range data {
		output += fmt.Sprintf("%-12s %-8s %7s\n", v.dept, v.name, fmt.Sprintf("%d", v.salary))
	}

	return output
}
