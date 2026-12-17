package main

import (
	"errors"
	"testing"
)

func TestSearch(t *testing.T) {
	dictionary := Dictionary{"test": "this is just a test"} //the inside is the key type outside just like slice/arr val type

	t.Run("known word", func(t *testing.T) {
		got, _ := dictionary.Search("test")
		want := "this is just a test"

		assertStrings(t, got, want)
	})
	t.Run("unknown word", func(t *testing.T) {
		_, err := dictionary.Search("unknown")
		assertError(t, err, ErrNotFound)
		// want := "could not find word"
		// //harusnya dpt nil buat kasus ini
		// if err == nil {
		// 	t.Fatal("expected to get error")
		// }
		// assertStrings(t, err.Error(), want)
	})
}

func TestAdd(t *testing.T) {
	t.Run("new word", func(t *testing.T) {
		dictionary := Dictionary{}
		err := dictionary.Add("test", "this is just a test")

		assertError(t, err, nil)//so capture the err after calling some api 

		want := "this is just a test"
		got, err := dictionary.Search("test")

		assertError(t, err, nil)
		assertStrings(t, got, want)
	})

	t.Run("existing word", func(t *testing.T) {
		word := "test"
		definition := "this is just a test"

		dictionary := Dictionary{word: definition}
		err := dictionary.Add(word, "new test")

		assertError(t, err, ErrWordExists)
		assertDefinition(t, dictionary, word, definition)
	})

}

func TestUpdate(t *testing.T) {
	t.Run("existing word", func(t *testing.T) {
		word := "test"
		definition := "this is just a test"
		dictionary := Dictionary{word: definition}

		newDefinition := "new def"

		err := dictionary.Update(word, newDefinition)
		assertError(t, err, nil)
		//pass back the new def if success
		assertDefinition(t, dictionary, word, newDefinition)
	})

	t.Run("new word", func(t *testing.T) {
		word := "test"
		definition := "this is a test"
		dictionary := Dictionary{}

		err := dictionary.Update(word, definition)

		assertError(t, err, ErrWordDoesNotExist)//have the expected returnee

		_, searchErr := dictionary.Search(word)//can prevent transitive failure by accessing it or by formally verified 
		assertError(t, searchErr, ErrNotFound)//this test if the unit have side effect or not 
	})

}

func TestDelete(t *testing.T){
	t.Run("existing word", func(t *testing.T) {
			word := "test"
			dictionary := Dictionary{word: "test definition"}
	
			err := dictionary.Delete(word)
	
			assertError(t, err, nil)
	
			_, err = dictionary.Search(word)
	
			assertError(t, err, ErrNotFound)
		})

	t.Run("non-exist word", func(t *testing.T) {
		word := "test"
		dictionary := Dictionary{}

		err := dictionary.Delete(word)

		assertError(t, err, ErrWordDoesNotExist)//shall be the same as err not exist key 
	})
	 
}

// here assert doesnt mutate the value in the t only read
func assertStrings(t testing.TB, got, want string) {
	t.Helper()

	if got != want {
		t.Errorf("got %q want %q", got, want)
	}
}

func assertError(t testing.TB, got, want error) {
	t.Helper()

	if !errors.Is(got, want) {
		//check if the error wrapped is comparable and shall be
		t.Errorf("got error %v want %v", got, want)
	}
}

func assertDefinition(t testing.TB, dictionary Dictionary, word, definition string) {
	t.Helper()

	got, err := dictionary.Search(word) //so this wrap the string and this like orchestrator
	if err != nil {
		t.Fatal("should find added word:", err)
	} //if returned nil get to should find added
	assertStrings(t, got, definition) //after finding value from here check with the wants
}

//the key type can only be comparable type
// this enable it to compare 2 different key
// comparable type is predeclared interface that can be compared with == and != operator
// comparable isnt defined for slices map and func
//
// types that are comparable in golang:
// numeric type float included
// bool, string, pointers,
// struct containing ONLY comparable type
//
// slice maps, functions channels and struct non comp
