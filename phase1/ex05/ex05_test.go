package ex05

import "testing"

var expected = `books: 12
after 2015:
  2016 Glasshouse Rules
  2016 Maps of Nowhere
  2017 Indexes and Other Lies
  2018 The Quiet Compiler
  2019 Salt and Circuitry
  2020 The Second Draft
  2021 Concurrency by Hand
  2022 Small Batches
authors with 2+ books:
  Dev Anand 4.50
  Mira Okafor 4.20
  Lena Fischer 4.07
  Tomas Reyes 3.75
tags:
  concurrency 1
  cooking 1
  databases 1
  drama 2
  essays 2
  fiction 4
  go 2
  programming 4
  scifi 1
  travel 2
  writing 1`

func TestSolve(t *testing.T) {
	output := solve("../../data/books.json")
	if expected != output {
		t.Fatalf("Expected:\n%q\n\nGot:\n%q\n", expected, output)
	}
}
