package ex07

import "testing"

var expected = `{
  "source": "books.json",
  "total": 12,
  "by_decade": [
    {
      "decade": 1990,
      "count": 1,
      "titles": [
        "Night Trains"
      ]
    },
    {
      "decade": 2000,
      "count": 1,
      "titles": [
        "Winter Ledger"
      ]
    },
    {
      "decade": 2010,
      "count": 7,
      "titles": [
        "A Field Guide to Errors",
        "Glasshouse Rules",
        "Indexes and Other Lies",
        "Maps of Nowhere",
        "Rivers of Glass",
        "Salt and Circuitry",
        "The Quiet Compiler"
      ]
    },
    {
      "decade": 2020,
      "count": 3,
      "titles": [
        "Concurrency by Hand",
        "Small Batches",
        "The Second Draft"
      ]
    }
  ],
  "missing_isbn": [
    "A Field Guide to Errors",
    "Salt and Circuitry",
    "Small Batches"
  ],
  "out_of_print": []
}
`

func TestSolve(t *testing.T) {
	output := solve("../../data/books.json")
	if output != expected {
		t.Fatalf("Expected:\n%q\nGot:\n%q\n", expected, output)
	}
}
