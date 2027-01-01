package main

import (
	"fmt"
	"io"
	"os"
	"time"
	"iter"
)

const (
	finalWord      = "Go!"
	countdownStart = 3
)
type Sleeper interface{
	Sleep()//satisfy have Sleep method 
}
type DefaultSleeper struct{}

func (d *DefaultSleeper) Sleep(){
	time.Sleep(1 * time.Second)
}

type ConfigureableSleeper struct{
	duration time.Duration
	sleep func(time.Duration)
}

func (c *ConfigureableSleeper) Sleep(){
	c.sleep(c.duration)//this will pass c.duration into func time.duration and casted into duration object 
}

//jadi setelah range keyword ada custom iterator type 
func countDownFrom(from int) iter.Seq[int]{
	return func(yield func(int) bool){
		for i:= from; i>0; i--{
			if !yield(i){
				return 
			}
		}
	}
}//use this iterator thingy to prevent 
//large heap allocation and let scanner stop early on break 
// stream item lazily instead allocating full slice

func Countdown(out io.Writer, sleeper Sleeper) {
	for i := range countDownFrom(3) {
		fmt.Fprintln(out, i)
		sleeper.Sleep()
		
		fmt.Print(time.Duration(countdownStart) * time.Second)
	}
	fmt.Fprint(out, finalWord)
}

func WrongCountdown(out io.Writer,sleeper Sleeper){
	for i:= countdownStart; i>0; i--{
		sleeper.Sleep()//jadi kita bisa panggil Sleep 
		//walaupun implementasi beda as long as
		// punya sleep method di implementasinyua 
	}
	for i:= countdownStart; i>0; i--{
		fmt.Fprintln(out, i)
	}
}

func main() {
	// sleeper := &DefaultSleeper{}
	sleeper := &ConfigureableSleeper{1 * time.Second, time.Sleep}
	Countdown(os.Stdout, sleeper)
}

//this routine automatically will return not instantly and we need to wait X second before getting 
// feedback loop
// extract the slow part which is sleep part
// this slow part become dependency which we can 
// control from the test 
// we can simulate or mock time.Sleep 
