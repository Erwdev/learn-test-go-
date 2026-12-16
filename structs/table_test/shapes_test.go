package main

import "testing"

func TestPerimeter(t *testing.T) {
	rectangle := Rectangle{10.0, 10.0}
	got := Perimeter(rectangle)
	want := 40.0

	if got != want {
		t.Errorf("got %.2f want %.2f", got, want)
	}
}

type Shape interface {
	Area() float64
}

//table driven test in golang
//using slice of struct here with two field
func TestArea(t *testing.T) {
	areaTest := []struct {
		name  string
		shape Shape
		hasArea  float64
	}{
		{name: "Rectangle", shape: Rectangle{Width: 12, Height: 6}, hasArea: 72.0},
		{name: "Circle", shape: Circle{Radius: 10}, hasArea: 314.1592653589793},
		{name: "Triangle", shape: Triangle{Base: 12, Height: 6}, hasArea: 36.0},
	} //ini struct biasa bukan interface cuman lebih implisit aja dan di assign ke variable
	//first part is shape with its definition juga buat initnya yang kedua want valuenya

	for _, tt := range areaTest {
		got := tt.shape.Area()
		if got != tt.hasArea {
			t.Errorf("got %g want %g", got, tt.hasArea)
		}
	}
}

//I think this is due to from the caller here that call the method variable on the type circle here
// we want to call it from one place only that have the same behaviour which is area calculation
// but now they both have different type
// and since golang is statically typed language
