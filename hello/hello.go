package main

import (
	"fmt"
)

const (
	SPANISH = "Spanish"
	FRENCH  = "French"

	englishHelloPrefix = "Hello, "
	spanishHelloPrefix = "Hola, "
	frenchHelloPrefix  = "Bonjour, "
)

func Hello(name string, language string) string {
	if name == "" {
		name = "World"
	}
	return greetingPrefix(language) + name
}

func greetingPrefix(language string) (prefix string) {
	switch language {
	case SPANISH:
		prefix = spanishHelloPrefix
	case FRENCH:
		prefix = frenchHelloPrefix
	default:
		prefix = englishHelloPrefix
	}
	return
}

func main() {
	fmt.Println(Hello("world", "English"))
}

//defining the variable for return value in the function definition instead of defining return prefix on return line 
//public function with Capital so Helloo is seen on other module while with lowercase is private to this file only 
//definition on the prefix string make go doc available 
