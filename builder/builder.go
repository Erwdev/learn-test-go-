package main

import (
	"fmt"
	"strings"
)

// the type points to type of argument accept pointer to builder
func printDetail(sb *strings.Builder) {
	fmt.Println(sb.String())
	fmt.Println("Len:", sb.Len())
	fmt.Println("Buffer cap:", sb.Cap())
}

func step1() {
	var sb strings.Builder //do not copy non-zero builder
	sb.WriteString("Hello")
	printDetail(&sb) //pass by reference
	sb.WriteString("World")
	printDetail(&sb)
	sb.WriteString("Hello")
	printDetail(&sb)
	sb.WriteString("World")
	printDetail(&sb)
}

func step2() {
	var sb strings.Builder
	sb.WriteByte('G')
	sb.WriteRune('ö') //multi byte char?
	sb.Write([]byte("lang"))
	printDetail(&sb)
}

func step3() {
	var sb strings.Builder
	printDetail(&sb)

	sb.WriteString("abc")
	printDetail(&sb)

	sb.Grow(100)
	printDetail(&sb)

	for i := 0; i < 200; i++ {
		sb.WriteByte('x')
		printDetail(&sb)
	}
}

func step4() {
	var sb strings.Builder
	sb.WriteString("first")
	printDetail(&sb)

	sb.Reset()
	printDetail(&sb)

	sb.WriteString("second")
	printDetail(&sb)
}

func step5() {
	var sb strings.Builder
	for i := 1; i <= 3; i++ {
		fmt.Fprintf(&sb, "line %d\n", i)
	}
	fmt.Print(sb.String())
}

func addGreeting(sb *strings.Builder, name string) {
	sb.WriteString("hi ")
	sb.WriteString(name)
	sb.WriteByte('\n')

}

func step6() {
	var sb strings.Builder
	addGreeting(&sb, "erwin")
	addGreeting(&sb, "widianto")
	fmt.Print(sb.String())
}

func step7() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("recovered", r)
		}
	}()
	var a strings.Builder
	a.WriteString("x")
	b := a // the fix is sharing a pointer using &a
	b.WriteString("y")
	fmt.Println(b.String())
}

func Join(items []string, sep string) string {
	if len(items) == 0 {
		return ""
	}

	n := len(sep) * (len(items) - 1)
	for _, item := range items {
		n += len(item)
	}

	var sb strings.Builder
	sb.Grow(n)
	for i, item := range items {
		if i > 0 {
			sb.WriteString(sep)
		}
		sb.WriteString(item)
	}
	return sb.String()
}

// comment on top of funciton will shown on quicktip
// create a function composition i think
func safeRun(f func()) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic: %v", r)
		}
	}()
	f()
	return nil
}

//the pattern defer func(){isinya}() is function literal or anon function 
// or closure the () behind the funct literal is calling it 

//safe run is using HoF, take function as argument 

func step8() {
	err := safeRun(func() {
		var a strings.Builder
		a.WriteString("x")
		b := a
		b.WriteString("y")
	})
	fmt.Println("error:", err)
}

func Reverse(s string) string {
	runes := []rune(s)

	var sb strings.Builder
	sb.Grow(len(s))
	for i := len(runes) - 1; i >= 0; i-- {
		sb.WriteRune(runes[i])//reversing using rune 
	}
	return sb.String()
}

func main() {
	step1()
	step2()
	step3()
	step4()
	step5()
	step6()
	step7()
	step8()

	fmt.Println(Join([]string{"a", "b", "c"}, ", "))
	fmt.Println(Join(nil, ", "))
	fmt.Println(Reverse("hello"))
	fmt.Println(Reverse("héllo, 世界"))
}
