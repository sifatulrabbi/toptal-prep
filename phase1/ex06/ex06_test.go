package ex06

import "testing"

var expected = `Ana Lima | ana@example.com | 31 | Lisbon | newsletter: yes
Bo Chen | n/a | unknown | Taipei | newsletter: no
Carl Otto | carl@example.com | unknown | n/a | newsletter: unset
Dina Rao | n/a | 45 | n/a | newsletter: yes
Eve Stone | eve@example.com | 0 | Leeds | newsletter: no
Farid Aziz | n/a | 27 | n/a | newsletter: unset`

func TestSolve(t *testing.T) {
	output := solve("../../data/profiles.json")
	if expected != output {
		t.Fatalf("Expected:\n%s\n\nGot:\n%s\n", expected, output)
	}
}
