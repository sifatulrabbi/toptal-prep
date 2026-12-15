package ex02

import (
	"bytes"
	"fmt"
	"testing"
)

func TestEx02(t *testing.T) {
	var out, errOut bytes.Buffer
	solve("../../data/numbers.txt", &out, &errOut)

	gotOut := out.String()
	gotErr := errOut.String()

	fmt.Printf("stdin:\n%s\n", gotOut)
	fmt.Printf("stderr:\n%s\n", gotErr)
}
