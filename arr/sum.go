package main

//the type here is expected to be size of 5 array, the size encoded to its type
// if want to not use slices and can have any size
func Sum(numbers []int) int {
	sum := 0
	for _, number := range numbers {
		sum += number
	}
	return sum
}

//this is a variadic function that can take var number of argument
func SumAll(numbersToSum ...[]int) []int {
	var sums []int
	for _, numbers := range numbersToSum {
		sums = append(sums, Sum(numbers))
	}
	return sums
}

//slice[low:high]
// or slice[start:stop], we not include the stop think the stop like wall
func SumAllTails(numbersToSum ...[]int) []int {
	var sums []int
	for _, numbers := range numbersToSum {
		if len(numbers) == 0 {
			sums = append(sums, 0)
		} else {
			tail := numbers[1:] //can do slicing with id like py
			sums = append(sums, Sum(tail))
		}
	}
	return sums
}

// lengthOfNumbers := len(numbersToSum)//there are 2
// sums := make([]int, lengthOfNumbers)//preallocate
// //but this can trigger runtime error if the oob error

// for i, numbers := range numbersToSum{
// 	sums[i] = Sum(numbers)
// }
// return sums
//
// slice nil belum ke attach ke array kosongan
// s := make([]int, 0, 5)
// s[0] = 1 // panic: index out of range [0] with length 0

//make copy of slice after slicing large slice 