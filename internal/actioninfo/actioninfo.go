package actioninfo

import "fmt"

type DataParser interface {
	Parse(string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	for _, data := range dataset {
		// Парсим строку
		err := dp.Parse(data)
		if err != nil {
			fmt.Println("Ошибка парсинга:", err)
			continue
		}

		// Получаем строку с информацией
		info, err := dp.ActionInfo()
		if err != nil {
			fmt.Println("Ошибка при формировании информации:", err)
			continue
		}

		// Выводим информацию
		fmt.Println(info)
	}
}
