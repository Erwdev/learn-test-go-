package iteration

import "strings"

// const repeatCount = 5

func Repeat(character string, repeatCount int) string {
	var repeated strings.Builder
	for i := 0; i < repeatCount; i++ {
		repeated.WriteString(character)
	}
	return repeated.String()
}

func RepeatConcat(character string, repeatCount int) string {
	var repeated string
	for i := 0; i < repeatCount; i++ {
		repeated += character
	}
	return repeated
}


/*old code since string is immutable in golang
 * wasting memory for copying everytime mutating
 * 	var repeated string
	for i := 0; i < repeatCount; i++ {
		repeated += character
	}
*/
