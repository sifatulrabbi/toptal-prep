package ex03

import (
	"bytes"
	"testing"
)

var validResult = `both:
  bo@example.com
  carl@example.com
  eve@example.com
only a:
  ana@example.com
  dina@example.com
  frank@example.com
only b:
  gina@example.com
  hank@example.com
  ivan@example.com
`

func TestEx03(t *testing.T) {
	var stdout bytes.Buffer
	solve([2]string{"../../data/a.txt", "../../data/b.txt"}, &stdout)
	outText := stdout.String()
	if outText != validResult {
		t.Fatalf("Expected:\n%q\nGot:\n%q\n", validResult, outText)
	}
}
