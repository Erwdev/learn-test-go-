package main 
import "math"

type Rectangle struct{
	Width float64
	Height float64
}//named collection field to collect data neatly 
//we add a receiver identifier before the name of the function 
func (r Rectangle) Area() float64{
	return r.Width * r.Height
}

type Circle struct{
	Radius float64
}

func (c Circle) Area() float64{
	return math.Pi * c.Radius * c.Radius
}

type Triangle struct{
	Base float64
	Height float64
}

func (t Triangle) Area() float64{
	return (t.Base * t.Height) * 0.5
}

func Perimeter(rectangle Rectangle) float64{
	return 2 * (rectangle.Width + rectangle.Height)
}


//regarding float64 comparison in golang arbitrary precision
// it will become unsafe once introduce values or calculations that not exactly representable like 0.1 or result of division
//we can then use package such as cmp or reflect to compare struct or even data structure for similiarity 
// 
// when calling t.Error we calling method error 
// on the instance of our t which have the type testing.T
// a method is a function with a receiver. A method declaration bind an identifier, the method name, to a method, and method with the receiver base type
// 
// we need to call method on isntance of a type \
// 
// when a method is called on variable of the type 
// we get the reference back to the data via receiver name which define which type current variable is inhibiting, in other language this is done using this. like python 
// just a convention for the receiver variable to be named first letter of type 