package iteration 

import (
	"testing"
	"fmt"
)
//use type B for the struct for benchmark testing unit
func BenchmarkRepeat(b *testing.B){
	//setup 
	for b.Loop(){
		Repeat("a",5)
	}//cleanup 
}
//b struct to access loop function 
func BenchmarkRepeatConcat(b *testing.B){
	for b.Loop(){
		RepeatConcat("a",5)
	} //below we can add some cleanup function after benchmarking
}

//below test is subbenchmark that will test differnt argument of the input and then wrapped inside is
// automated iteration that will be ran by b.Loop()
func BenchmarkRepeatConcatManual(b *testing.B){
	for _, n:= range []int{5, 100, 10000}{
		b.Run(fmt.Sprintf("count=%d", n), func(b *testing.B){
			for b.Loop(){
				RepeatConcat("a",5)
			}
		})
	}
}

func BenchmarkRepeatManual(b *testing.B){
	for _, n:= range []int{5, 100, 10000}{
		b.Run(fmt.Sprintf("count=%d", n), func(b *testing.B){
			for b.Loop(){
				Repeat("a",5)
			}
		})
	}
}

func TestRepeat(t *testing.T){
	repeated := Repeat("a",6)
	expected := "aaaaaa"

	if repeated != expected{
		t.Errorf("expected %q but got %q", expected, repeated)
	}
}

func ExampleRepeat(){
	res := Repeat("a",6)
	fmt.Println(res)
	// Output: aaaaaa
}

//use argument -bench="." to include all the benchmark listed here on each routine 
// 

//print b.N for the number of iteration it ran , will be determined by the compiler or system magic 
// 
// op is iteration of benchmark body one op= one call to Repeat(xx)