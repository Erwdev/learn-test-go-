package integers

import (
	"testing"
	"fmt"
)

func TestAdder(t *testing.T){
	sum := Add(2, 2)
	expected := 4

	if sum != expected{
		t.Errorf("expected '%d' but got '%d", expected, sum)
	}
}

func ExampleAdd(){
	sum := Add(1,5)
	fmt.Println(sum)
	// Output: 6
}//add output comment into this function to make example be executed 
//example will make it visible in the go doc when opening our package 