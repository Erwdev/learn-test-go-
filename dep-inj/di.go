package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
)
//buffer itu punya method io.writer di implementasinya
// selain itu ada juga file dan stdout yang implement the same thing 
// writer *bytes.Buffer first argument uses more specific bytes writer
func Greet(writer io.Writer, name string) {
	// fmt.Printf("Hello, %s", name)//writes to stdOut
	fmt.Fprintf(writer, "Hello, %s", name)
}

func MyGreeterHandler(w http.ResponseWriter, r *http.Request) {
	Greet(w, "world")
}//dependency injection with function parameter

func main() {
	Greet(os.Stdout, "Elodie")
	log.Fatal(http.ListenAndServe(":5001", http.HandlerFunc(MyGreeterHandler)))
}

//use constructor injection for the long lived collborators and service 
