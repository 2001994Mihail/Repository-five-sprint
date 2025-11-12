package personaldata

import "fmt"

// Personal содержит персональные данные пользователя
type Personal struct {
	Name   string
	Weight float64
	Height float64
}

// Print выводит данные пользователя
func (p Personal) Print() {
	fmt.Printf("Имя: %s\n", p.Name)
	fmt.Printf("Вес: %.1f\n", p.Weight)
	fmt.Printf("Рост: %.2f\n", p.Height)
}
