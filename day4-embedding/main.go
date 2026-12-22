package main

import "fmt"

type Base struct {
	ID        int
	CreatedBy string
}

func (b Base) Label() string {
	return fmt.Sprintf(" #%d is created by %s", b.ID, b.CreatedBy)
}

type User struct {
	Base
	Email string
}

type Order struct {
	Base
	Total float64
}

func (o Order) Label() string {
	return fmt.Sprintf("Order #%d Total=%.2f", o.ID, o.Total)
}

type Labeler interface {
	Label() string
}

func printLabel(l Labeler) {
	fmt.Println(l.Label())
}

func main() {
	user := User{
		Base:  Base{ID: 7, CreatedBy: "ashish"},
		Email: "a@x.com",
	}

	order := Order{
		Base:  Base{ID: 42, CreatedBy: "ashish"},
		Total: 199.5,
	}

	printLabel(user)
	printLabel(order)

	fmt.Println(order.Base.Label())
}
