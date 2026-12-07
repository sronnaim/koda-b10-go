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
  total := int64(0)

  for _, amount := range amounts {
    total += amount
  }

  if total <= 0 {
    return fmt.Errorf("total amounts cannot be equal or lower than 0")
  }

  fmt.Printf("Bank payment successfull with account %s, total: %d\n", b.accountNumber, total)
  return nil
}

type OnlineGateway struct {
  pocketName string
  pocketNumber string
}

func NewOnlineGateway(pocketNumber string) *OnlineGateway {
  return &OnlineGateway{
    pocketNumber: pocketNumber,
  }
}

func (o *OnlineGateway) Pay(amounts []int64) error {
  total := int64(0)

  for _, amount := range amounts {
    total += amount
  }

  if total <= 0 {
    return fmt.Errorf("total amounts cannot be equal or lower than 0")
  }

  fmt.Printf("Online payment successfull with pocket %s, total: %d\n", o.pocketName, total)
  return nil
}

type FakeGateway struct {
  total int64
}

func NewFakeGateway() *FakeGateway {
  return &FakeGateway{}
}

func (f *FakeGateway) Pay(amounts []int64) error {
  total := int64(0)

  for _, amount := range amounts {
    total += amount
  }

  if total <= 0 {
    return fmt.Errorf("total amounts cannot be equal or lower than 0")
  }

  f.total = total
  return nil
}

func PayWithGateway(amounts []int64, p IPaymentGateway)  {
  if err := p.Pay(amounts); err != nil {
    fmt.Printf("Payment failed: %s\n", err.Error())
  }
}