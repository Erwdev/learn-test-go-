package main

import "testing"

type Shape interface{
	Area() float64 //must have Area method with return type float64
}

func TestPerimeter(t *testing.T) {
	rectangle := Rectangle{10.0, 10.0}
	got := Perimeter(rectangle)
	want := 40.0

	if got != want {
		t.Errorf("got %.2f want %.2f", got, want)
	}
}

func TestArea(t *testing.T) {
	checkArea := func(t testing.TB, shape Shape, want float64){
		got := shape.Area()
		if got != want {
			t.Errorf("got %g want %g", got, want)
		}
	}//this got more decoupled 
	
	t.Run("rectangles", func(t *testing.T) {
		rectangle := Rectangle{12.0, 6.0}
		checkArea(t, rectangle, 72.0)
	})

	t.Run("circles", func(t *testing.T){
		circle := Circle{10}
		checkArea(t, circle, 314.1592653589793)
	})//in the first place why do we need an interface
}
//I think this is due to from the caller here that call the method variable on the type circle here 
// we want to call it from one place only that have the same behaviour which is area calculation 
// but now they both have different type 
// and since golang is statically typed language
