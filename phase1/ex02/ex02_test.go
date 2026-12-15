package ex02

import (
	"bytes"
	"fmt"
	"testing"
)

var (
	expectedOut = `count: 10
sum: 1000458
min: -15
max: 999999
mean: 100045.80
median: 29.5
`
	expectedErr = `line 6: "abc"
line 7: "12.5"
line 11: "3 4"
line 13: "0x1F"
`
)

func TestEx02(t *testing.T) {
	var stdout, stderr bytes.Buffer
	solve("../../data/numbers.txt", &stdout, &stderr)

	gotOut := stdout.String()
	gotErr := stderr.String()

	if expectedOut != gotOut {
		t.Fatalf("Outputs don't match. Expected:\n%q\n\nGot:\n%q\n", expectedOut, gotOut)
	}
	if expectedErr != gotErr {
		t.Fatalf("Errors don't match. Expected:\n%s\n\nGot:\n%s\n", expectedErr, gotErr)
	}

	fmt.Printf("stdin:\n%s\n", gotOut)
	fmt.Printf("stderr:\n%s\n", gotErr)
}
