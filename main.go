package main

import "fmt"

type Numbers struct {
	num1 int
	num2 int
}
type NumbersInterface interface {
	Sum() int 
	Multiply() int 
	Division() float64
	Substract() int
}
func (n Numbers) Sum() int {
	return n.num1 + n.num2 
}
func (n Numbers) Multiply() int {
	return n.num1 * n.num2 
}
func (n Numbers) Division() float64 {
	return float64(n.num1) / float64(n.num2) 
}
func (n Numbers) Substract() int {
	return n.num1 - n.num2 
}

func main() {
	var i NumbersInterface
	numbers := Numbers{97,868}
	i = numbers
	fmt.Printf("Сумма: %d\n", i.Sum())
	fmt.Printf("Умножение: %d\n", i.Multiply())
	fmt.Printf("Деление: %f\n", i.Division())
	fmt.Printf("Разность: %d\n", i.Substract())
	 
}