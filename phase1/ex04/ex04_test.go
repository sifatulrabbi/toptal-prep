package ex04

import "testing"

var expected = `Design       Nabila     88000
Design       Sadia      88000
Engineering  Karim     120000
Engineering  Tania     120000
Engineering  Ayesha     95000
Engineering  Rahim      95000
Sales        Farhan     82000
Sales        Imran      70000
`

func TestSolve(t *testing.T) {
	output := solve()
	if output != expected {
		t.Fatalf("Expected:\n%s\nGot:\n%s\n", expected, output)
	}
}
