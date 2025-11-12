package actioninfo

import "fmt"

// DataParser интерфейс для парсинга и получения информации о данных
type DataParser interface {
	Parse(datastring string) error
	ActionInfo() (string, error)
}

// Info обрабатывает набор данных и выводит информацию
func Info(dataset []string, dp DataParser) {
	for i, data := range dataset {
		err := dp.Parse(data)
		if err != nil {
			fmt.Printf("Ошибка парсинга данных '%s' (строка %d): %v\n", data, i+1, err)
			continue
		}

		info, err := dp.ActionInfo()
		if err != nil {
			fmt.Printf("Ошибка получения информации (строка %d): %v\n", i+1, err)
			continue
		}

		fmt.Println(info)
		fmt.Println("---") // Добавлен разделитель
	}
}
