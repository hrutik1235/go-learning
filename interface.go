package main

import "fmt"

type checkout struct {

}

func (checkout checkout) makePayment(amount float32) {
	checkout.makePayment(amount)
}

type stripe struct {

}

func (s stripe) pay(amount float32) {
	fmt.Println("making payment using stripe: ", amount)
}

func payment() {

	payment := checkout{};
	payment.makePayment(30)
}

