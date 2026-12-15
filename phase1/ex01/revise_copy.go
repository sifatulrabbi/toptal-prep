package ex01

import (
	"fmt"
)

func reviseCopy() {
	arr := [10]int{10, 20, 30, 40, 50, 60, 70, 80, 90, 99}

	insertAtArr(&arr, 0, 100)
	insertAtArr(&arr, 5, 100)
}

func insertAtArr(arr *[10]int, i, v int) {
	printWithPadding("\ninitial arr", arr)
	printWithPadding("arr[i+1:]", arr[i+1:])
	printWithPadding("arr[i:len(arr)-1]", arr[i:len(arr)-1])
	copy(arr[i+1:], arr[i:len(arr)-1])
	printWithPadding("after copy", arr)
	arr[i] = v
	printWithPadding("after arr\n", arr)
}

func printWithPadding(label string, arr interface{}) {
	fmt.Printf("%20s = %v\n", label, arr)
}
