package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

//here will be using httptest to test http call
// select to sync process or software leel thread
func TestRacer(t *testing.T) {
	slowServer := makeDelayedServer(20 * time.Millisecond)
	fastServer := makeDelayedServer(0 * time.Millisecond)//this contain anon function with handlerfunction 
	//so this is an adapter which enable us to define a handler function from type HandlerFunc
	defer slowServer.Close()//will run near the end nice well near the need close line
	defer fastServer.Close()
	
	slowURL := slowServer.URL
	fastURL := fastServer.URL//use URL method to convert into mock url 

	want := fastURL
	got := Racer(slowURL, fastURL)

	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func makeDelayedServer(delay time.Duration) *httptest.Server{
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request){
		time.Sleep(delay)
		w.WriteHeader(http.StatusOK)
	}))
}