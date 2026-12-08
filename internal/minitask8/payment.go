package minitask8

import "fmt"

type IPaymentGateway interface {
	Pay([]int64) error
}

type BankGateway struct {
	accountNumber string
}

func NewBankGateway(accountNumber string) *BankGateway {
	return &BankGateway{
		accountNumber: accountNumber,
	}
}

func (b *BankGateway) Pay(amounts []int64) error {
	var total int64

	for _, amount := range amounts {
		if amount <= 0 {
			return fmt.Errorf("amount cannot be equal or lower than 0")
		}

		total += amount
	}

	fmt.Printf("Bank payment successfull with account %s, total: %d\n", b.accountNumber, total)
	return nil
}

type OnlineGateway struct {
	pocketName   string
	pocketNumber string
}

func NewOnlineGateway(pocketName string, pocketNumber string) *OnlineGateway {
	return &OnlineGateway{
		pocketName:   pocketName,
		pocketNumber: pocketNumber,
	}
}

func (o *OnlineGateway) Pay(amounts []int64) error {
	var total int64

	for _, amount := range amounts {
		if amount <= 0 {
			return fmt.Errorf("amount cannot be equal or lower than 0")
		}

		total += amount
	}

	fmt.Printf("Online payment successfull with pocket %s, total: %d\n", o.pocketName, total)
	return nil
}

type FakeGateway struct {
	total []int64
}

func NewFakeGateway() *FakeGateway {
	return &FakeGateway{
		total: make([]int64, 1),
	}
}

func (f *FakeGateway) Pay(amounts []int64) error {
	for _, amount := range amounts {
		if amount <= 0 {
			return fmt.Errorf("amount cannot be equal or lower than 0")
		}

		f.total[0] += amount
	}

	return nil
}

func (f *FakeGateway) ShowTotal() {
	fmt.Printf("Total paid: %d\n", f.total[0])
}

func PayWithGateway(p IPaymentGateway, amounts []int64) {
	if err := p.Pay(amounts); err != nil {
		fmt.Printf("Payment failed: %s\n", err.Error())
	}
}
