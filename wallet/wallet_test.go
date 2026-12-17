package main

import (
	"errors"
	"testing"
)

var sink Bitcoin

func TestWallet(t *testing.T) {

	t.Run("deposit sub-test", func(t *testing.T) {
		wallet := Wallet{}          //init struct of wallet with its field
		wallet.Deposit(Bitcoin(10)) //use getter method for safety idk why
		assertBalance(t, wallet, Bitcoin(10))
	})
	t.Run("withdraw", func(t *testing.T) {
		wallet := Wallet{balance: Bitcoin(20)}
		// err := wallet.Withdraw(Bitcoin(10))
		err := ProcessWithdrawal(&wallet, "acc-122", Bitcoin(10))

		assertNoError(t, err)
		assertBalance(t, wallet, Bitcoin(10))
	}) //no overdraft case when there are no fund
	t.Run("withdraw insufficient funds", func(t *testing.T) {
		startingBalance := Bitcoin(20)
		wallet := Wallet{balance: startingBalance}

		err := ProcessWithdrawal(&wallet, "acc-123", Bitcoin(100))
		//the assert error will run if the err is retunrned from withdrww
		assertError(t, err, ErrInsufficientFunds)
		assertBalance(t, wallet, startingBalance)
		//one behaviour per sub test 
		// one checks or assert the return value prevent panic
		// one for state change or expexted
	}) //access value that is nil will cause RUNTIME PANIC
}

const startingBalance = Bitcoin(20)

func TestWalletTable(t *testing.T) {
	//here we need to define not sufficient and other errors
	walletTestTable := []struct {
		name        string
		account     string
		amount      Bitcoin
		wantBalance Bitcoin
		wantErr     error
	}{
		{"withdraw part of balance", "acc-101", 10, startingBalance - 10, nil},
		{"withdraw exact balance", "acc-102", 20, 0, nil},
		{"withdraw one unit", "acc-103", 1, startingBalance - 1, nil},
		{"withdraw zero", "acc-104", 0, startingBalance, ErrInvalidAmount},
		{"overdraft by one", "acc-105", 21, startingBalance, ErrInsufficientFunds},
		{"overdraft large", "acc-106", 100, startingBalance, ErrInsufficientFunds},
		{"negative amount", "acc-107", -5, startingBalance, ErrInvalidAmount},
		{"empty account id", "", 10, startingBalance, ErrEmptyAccountID},
	}

	for _, tt := range walletTestTable {
		t.Run(tt.name, func(t *testing.T) {
			wallet := Wallet{balance: startingBalance}
			err := ProcessWithdrawal(&wallet, tt.account, tt.amount)

			if tt.wantErr != nil {
				assertError(t, err, tt.wantErr)
			} else {
				assertNoError(t, err)
			}
			assertBalance(t, wallet, tt.wantBalance)
		})
	}
}

func TestBigWalletCopy(t *testing.T) {
	w := BigWallet{balance: Bitcoin(10)}

	t.Logf("original  &w.balance = %p", &w.balance)
	checkValue(t, w)
	checkPointer(t, &w)
}

func checkValue(t *testing.T, w BigWallet) {
	t.Logf("value ptr  &w.balance = %p  (different: it is a copy)", &w.balance)
}

func checkPointer(t *testing.T, w *BigWallet) {
	t.Logf("pointer    &w.balance = %p  (same: it is the original)", &w.balance)
}

func TestBitcoin(t *testing.T) {
	t.Run("Bitcoin string", func(t *testing.T) {
		btc := Bitcoin(100)
		got := btc.String()
		want := "100 BTC"

		if got != want {
			t.Errorf("got %s want %s", got, want)
		}
	})
}

// here idk N where does that come from or determined by golang
// here b.N will be automatic depending our machine
// it stop multiplying if time is 1 second on our machine so itgets measurement not too fast to prevent division by 0, by default ere only alloc report no need to divide only per op here
func BenchmarkDeposit(b *testing.B) {
	wallet := Wallet{}
	b.ReportAllocs() //by default will output allocation to heap stats
	//htis loop can be in b.Loop() form
	for b.Loop() {
		wallet.Deposit(Bitcoin(1))
	}
	assertBalance(b, wallet, Bitcoin(b.N)) //if assert helper is inside a function then it will become closures
}

func BenchmarkProcessWithdrawal(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		wallet := Wallet{balance: Bitcoin(20)} //new object each time
		_ = ProcessWithdrawal(&wallet, "acc-101", Bitcoin(10))
	}
}

func BenchmarkProcessWithdrawalInsufficient(b *testing.B) {
	b.ReportAllocs()
	wallet := Wallet{balance: Bitcoin(20)}
	for b.Loop() {
		_ = ProcessWithdrawal(&wallet, "acc-123", Bitcoin(100)) // failure path, balance unchanged
	}
}

func BenchmarkBigWalletReceivers(b *testing.B) {
	w := BigWallet{balance: Bitcoin(10)}

	b.Run("value receiver", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			w.BalanceValue() //sink is deprecated and automatically
		}
	})

	b.Run("pointer receiver", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			w.BalancePointer()
		}
	})
}

func assertNoError(t testing.TB, got error) {
	t.Helper()
	if got != nil {
		t.Fatal("got error but shall be none")
	}
} //now errcheck will check the returned err from routine if it already handled orno

func assertBalance(t testing.TB, wallet Wallet, want Bitcoin) {
	t.Helper()
	got := wallet.Balance()

	if got != want {
		t.Errorf("got %s want %s", got, want)
	} //t.method flag failed and append to log it already mutate the object test
}

func assertError(t testing.TB, got, want error) {
	t.Helper()
	if got == nil {
		t.Fatal("didnt get error but wanted")
	} //fatal will return from here to prvent panic
	if !errors.Is(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
	//in here we test agains a method that shall have specified error string output
	//we can refactor by extracting this into real function

}

//this will be later resolved to *wallet the address of the var that contain init struct
//then it is private outside the package defined in here its main
// the receiver is separated from the argument
//custom type wrapper for contiguous with the header it will be passed by value so copied independent

// // // simplified from the standard library
// type T struct {
// 	common            // embedded struct: holds most of the state
// 	isEnvSet bool
// 	context  *testContext
// }

// type common struct {
// 	mu       sync.RWMutex
// 	output   []byte     // logs collected
// 	failed   bool       // set by Errorf / Fail
// 	skipped  bool
// 	helperPCs map[uintptr]struct{}   // functions marked by t.Helper()
// 	cleanups []func()
// 	name     string
// 	parent   *common
// 	// ... more
// }
