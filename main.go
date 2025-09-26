package main

import "fmt"

// базовая структура
type Human struct {
	Name string
	Age  int
}

// метод для Human
func (h Human) SayHello() {
	fmt.Printf("Привет, меня зовут %s, мне %d лет\n", h.Name, h.Age)
}

// метод для Human
func (h Human) IsAdult() bool {
	return h.Age >= 18
}

// структура, которая встраивает Human
type Action struct {
	Human // встраивание (embedded struct)
	Role  string
}

// метод для Action
func (a Action) DoSomething() {
	fmt.Printf("%s делает что-то как %s\n", a.Name, a.Role)
}

func main() {
	// создаём Action с встроенным Human
	a := Action{
		Human: Human{
			Name: "Стас",
			Age:  99,
		},
		Role: "backend-разработчик",
	}

	// вызываем методы Human через Action
	a.SayHello()
	fmt.Println("Совершеннолетний?", a.IsAdult())

	// метод Action
	a.DoSomething()
}
