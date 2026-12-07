package minitask8

import "fmt"

func HandlePayment() {
  small := []int64{
      1000, 2000, 5000, 7500, 10000,
      12500, 15000, 20000, 25000, 30000,
  }

  medium := []int64{
      50000, 75000, 100000, 125000, 150000,
      175000, 200000, 250000, 300000, 350000,
      400000, 450000,
  }

  large := []int64{
      500000, 750000, 1000000, 1500000, 2000000,
      2500000, 3000000, 5000000, 7500000, 10000000,
  }

  largeInvalid := []int64{
      500000, 750000, 1000000, -1500000, 2000000,
      -2500000, -3000000, -5000000, 7500000, -10000000,
  }

  bankGateway := NewBankGateway("111679")
  onlineGateway := NewOnlineGateway("123456987")
  fakeGateway := NewFakeGateway()

  invoices := [][]int64{small, medium, large, largeInvalid}

  for _, i := range invoices {
    PayWithGateway(i, bankGateway)
    PayWithGateway(i, onlineGateway)
    PayWithGateway(i, fakeGateway)

    if fakeGateway.total >= 0 {
      fmt.Printf("Fake payment successfull, total paid: %d\n", fakeGateway.total)
    }
  }
}