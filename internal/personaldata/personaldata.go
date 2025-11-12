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
	fmt.Printf("Вес: %.2f кг.\n", p.Weight) // Добавлено кг. и форматирование
	fmt.Printf("Рост: %.2f м.\n", p.Height) // Добавлено м. и форматирование
}
