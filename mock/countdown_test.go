package main

import (
	"bytes"
	"reflect"
	"testing"
	"time"
)

const (
	wantString = `3
2
1
Go!`
	write = "write"
	sleep = "sleep"
)

type SpyTime struct{
	durationSlept time.Duration
}

func (s *SpyTime) SetDurationSlept(duration time.Duration){
	s.durationSlept = duration 
}//setter for struct spytime 

type SpySleeper struct {
	Calls int
}

func (s *SpySleeper) Sleep() {
	s.Calls++
}

type SpyCountdownOperations struct {
	Calls []string //slice of string
}

func (s *SpyCountdownOperations) Sleep() {
	s.Calls = append(s.Calls, sleep)
} //hijack sleep and append this magic string

func (s *SpyCountdownOperations) Write(p []byte) (n int, err error) {
	s.Calls = append(s.Calls, write)
	return
} //this implement its own write to verify as io.writer that have write method inside

func TestConfigureableSleeper (t *testing.T){
	sleepTime := 5 * time.Second

	spyTime := &SpyTime{}//as reference cause we need to track this new init object
	sleeper := ConfigureableSleeper{sleepTime, spyTime.SetDurationSlept}
	sleeper.Sleep()// jadi dia disini passing 
	//custom method buat di configureable duration 
	// jadi kita bisa inject dep dari testing mock 
	// terus implement sleep

	if spyTime.durationSlept != sleepTime{
		t.Errorf("should have slept for %v but for %v", sleepTime, spyTime.durationSlept)
	}
}

func TestCountdown(t *testing.T) {
	t.Run("happy path", func(t *testing.T) {
		buffer := &bytes.Buffer{}
		spySleeper := &SpySleeper{}

		Countdown(buffer, spySleeper)

		got := buffer.String()
		want := wantString
		//use backtick for multiline string and also the backtick here include the editor tab char into the string
		if got != want {
			t.Errorf("got %q want %q", got, want)
		}

		if spySleeper.Calls != 3 {
			t.Errorf("not enough calls to sleeper, want 3 got %d", spySleeper.Calls)
		}
	})

	t.Run("sleep before print", func(t *testing.T) {
		spySleepPrinter := &SpyCountdownOperations{}
		Countdown(spySleepPrinter, spySleepPrinter)

		want := []string{
			write,
			sleep,
			write,
			sleep,
			write,
			sleep,
			write,
		}

		if !reflect.DeepEqual(want, spySleepPrinter.Calls) {
			t.Errorf("wanted calls %v got %v", want, spySleepPrinter.Calls)
		}
	})
}

//in the implementation note it says the struct
// contain the offset and also []byte array and last op
//initializing custom buffer dependency
//need to inspect more about runtime reflection here 
// it implement deep equal to compare type with infered type 
// if the mocking code is too complicated we need to extract and make a lot of struct just to test the module 
// BREAK THE module apart too many doing things
// dependencies are too much here 
// well designed code is easy to test
// 
// SPY are to locked with the implementation if gonna spy then need to care about the details 
// we can use framework to make our life easier instead of creating bucnh of interface just to test timesleep and ordering is correct in this implementation 