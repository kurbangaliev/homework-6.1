package main

import "fmt"

type PaymentProcessor interface {
	Process(amount float64) string
}

type CreditCard struct {
	Owner          string
	CardNumber     string
	ExpirationDate string
	CVV            string
}
type CryptoWallet struct {
	RecoveryPhrase string
	Password       string
	WalletAddress  string
	PrivateKeys    string
}

func (cred *CreditCard) Process(amount float64) string {
	return fmt.Sprintf("Process Credit Card: Owner=%s Amount=%.2f", cred.Owner, amount)
}

func (cred *CryptoWallet) Process(amount float64) string {
	return fmt.Sprintf("Process Crypto Wallet: Address=%s Amount=%.2f", cred.WalletAddress, amount)
}

func main() {
	var paymentProcesses []PaymentProcessor
	var creditCard CreditCard = CreditCard{
		Owner:          "Vasiliy Ivanov",
		CardNumber:     "1234 5678 9012 3456",
		ExpirationDate: "2022-01-01",
		CVV:            "123",
	}
	var cryptoWallet CryptoWallet = CryptoWallet{
		RecoveryPhrase: "1234 5678 9012 3456",
		Password:       "123456",
		WalletAddress:  "Ivan Vailyev",
		PrivateKeys:    "123456",
	}
	paymentProcesses = append(paymentProcesses, &creditCard)
	paymentProcesses = append(paymentProcesses, &cryptoWallet)

	for _, paymentProcess := range paymentProcesses {
		fmt.Println(paymentProcess.Process(1000))
	}
}
