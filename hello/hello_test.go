package main
import "testing"

//introducing sub test using method run T.run
// the call uses goroutine and terminated until call again back
func TestHello(t *testing.T) {
	t.Run("saying hello to people", func(t *testing.T){
		got := Hello("Chris","English" )
		want := "Hello, Chris"
		assertCorrectMessage(t, got, want)
	})

	t.Run("say, 'Hello, World' when empty string is passed",func(t *testing.T){
		got := Hello("","English")
		want := "Hello, World"
		assertCorrectMessage(t, got, want)
	})

	t.Run("in Spanish", func(t *testing.T){
		got := Hello("Elodie", "Spanish")
		want := "Hola, Elodie"
		assertCorrectMessage(t, got, want)
	})

	t.Run("in French", func(t *testing.T){
		got := Hello("Aime", "French")
	want := "Bonjour, Aime"
		assertCorrectMessage(t, got, want)
	})
}

func assertCorrectMessage(t testing.TB, got, want string){
	t.Helper()//tell this method is a helper 
	if got != want {
		t.Errorf("got %q want %q", got, want)
	}
}

//got, want string shorthand for consecutive type assertion
//t testing.TB is an interface that both testing.T and B satisfy 

//the name of the unit testing must start with capital letter
//Test and not lowercase like TestHello , camelcase works
//the (* testing.T) refer to the T type that lives in testing package 
//pointer to testing.T struct 
//errorf keeps the program running but mark the test failed and and log message 
// fatalf marks failed and stop  