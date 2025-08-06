package main

import "fmt"

type payment struct {
	gateway struct{}
}

func (checkout payment) makePayment(amount float32) {
	stripe := stripe{};
	stripe.pay(amount)
}

type stripe struct {

}

type PaymentStatus string 

const (
	Received PaymentStatus = "received" 
	Confirmed  = "confirmed"
)

func (s stripe) pay(amount float32) {
	fmt.Println("making payment using stripe: ", amount)
}

func changeStatus(status PaymentStatus) {
	fmt.Println("Status: ", status)
}

func main() {
	// payment := payment{
	// 	gateway: stripe{},
	// }
	// payment.makePayment(30)
	changeStatus(Confirmed)
}