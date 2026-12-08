// package main

// import "fmt" 

// func nextToken(i, j int) int {
// 	i = j
// 	j++
// 	return j
// }

// func main() {
// 	array := []string{"a", "b", "c"}

// 	i := 0
// 	j := 0
// 	position := 0

// 	fmt.Println(array[position])
// 	position = nextToken(i, j)
// 	i, j = position, position
// 	fmt.Println(array[position])
// 	position = nextToken(i, j)
// 	i, j = position, position
// 	fmt.Println(array[position])
// }