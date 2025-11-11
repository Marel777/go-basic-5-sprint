// В пакете определена структура с данными пользователя.
package personaldata

import "fmt"

// Структура с данными пользователя.
type Personal struct {
	Name   string
	Weight float64
	Height float64
}

// Метод выводи на экран данные структуры пользователя.
func (p Personal) Print() {
	fmt.Printf("Имя: %s\n", p.Name)
	fmt.Printf("Вес: %.2f кг.\n", p.Weight)
	fmt.Printf("Рост: %.2f м.\n", p.Height)
}
