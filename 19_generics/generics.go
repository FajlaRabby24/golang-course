package main

import "fmt"

// func printSlice(items []int) {
// 	for _, item := range items {
// 		fmt.Println(item)
// 	}
// }
// func printStringSlice(items []string) {
// 	for _, item := range items {
// 		fmt.Println(item)
// 	}
// }

// func printGenericSlice[T interface{}](items []T) {
// func printGenericSlice[T any](items []T) {
// func printGenericSlice[T int | string](items []T) {
func printGenericSlice[T comparable, V string](items []T, name V) {
	for _, item := range items {
		fmt.Println(item, name)
	}
}

// *LIFO
type stack[T any] struct {
	elements []T
}

func main() {
	// myStack := stack[string]{
	// 	elements: []string{"golang"},
	// }

	// fmt.Println(myStack)

	// nums := []int{1, 2, 3}
	// names := []string{"golang", "typescript"}
	vals := []bool{true, false, true}
	// printStringSlice(names)
	printGenericSlice(vals, "john")
}
