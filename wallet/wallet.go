package main 

import (
	"fmt"
	"errors"
)
//value global to the package 
var (
	ErrInsufficientFunds = errors.New("cannot withdraw, insufficient funds")
	ErrInvalidAmount     = errors.New("amount must be positive")
	ErrEmptyAccountID    = errors.New("account id is required")
)

type Bitcoin int
type Stringer interface {
	String() string //accept the any type if it has method
	//String() with return type string
} //this enables us to
type Wallet struct {
	balance Bitcoin
} //if a symbol which is var, types, func start with lower
type BigWallet struct{
	balance Bitcoin
	history [1024]Bitcoin //this will create array with length 1024 that is empty or nil valued 1024*8 8192 bytes = 8kb 
}

func (w BigWallet) BalanceValue() Bitcoin{
	return w.balance
}

func (w *BigWallet) BalancePointer() Bitcoin{
	return w.balance
}


func (b Bitcoin) String() string {
	return fmt.Sprintf("%d BTC", b)
}

func (w *Wallet) Deposit(amount Bitcoin) {
	//automatically dereferenced from the struct it attaches to
	w.balance += amount
}

func (w *Wallet) Balance() Bitcoin {
	return w.balance
}

func (w *Wallet) Withdraw(amount Bitcoin) error{
	if amount > w.balance{
		return ErrInsufficientFunds//this will return error std type 
	}
	w.balance -= amount
	return nil
} 

//this will wrap the error inside this business logic mockup that will have its flow here will return err type if withdraw is not sufficient 
func ProcessWithdrawal(wallet *Wallet, accountID string, amount Bitcoin) error {
	if accountID == ""{
		return ErrEmptyAccountID
	}

	if amount <= 0 {
		return ErrInvalidAmount
	}
	
	if err := wallet.Withdraw(amount); err != nil{
		return fmt.Errorf("processing withdrawal for acc %s: %w", accountID, err)
	}//ohh this one is chaining the error from the withdraw here and it is being wrapped with the identifier account here 
	return nil 
}

//go copies VALUE when passing to functino or method if need to mutate state then use POINTER 
// 
// database connecitn pool that not need new each time 