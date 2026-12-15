package ex01

import "testing"

func TestSolve(t *testing.T) {
	wordOrder := [5]string{"the", "fox", "dog", "is", "lazy"}
	freqOrder := [5]int{9, 5, 5, 3, 3}
	result := solve("../../data/words.txt")
	for i, v := range result {
		if wordOrder[i] != v.w {
			t.Errorf("Want: %s:%d | got: %s:%d", wordOrder[i], freqOrder[i], v.w, v.c)
		}
		if freqOrder[i] != v.c {
			t.Errorf("Want: %s:%d | got: %s:%d", wordOrder[i], freqOrder[i], v.w, v.c)
		}
	}
}
