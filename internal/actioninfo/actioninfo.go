package actioninfo

import (
	"fmt"
	"log"
)

type DataParser interface {
	// TODO: добавить методы
	Parse(data string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	// TODO: реализовать функцию
	for _, data := range dataset {
		// Парсим строку
		if err := dp.Parse(data); err != nil {
			log.Printf("Parsing error: %v", err)
			continue
		}

		// Получаем и выводим инфо
		info, err := dp.ActionInfo()
		if err != nil {
			log.Printf("Error receiving information: %v", err)
			continue
		}

		fmt.Println(info)
	}
}
