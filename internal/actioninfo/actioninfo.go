package actioninfo

import "log"

type DataParser interface {
	// TODO: добавить методы
	Parse(string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	// TODO: реализовать функцию
	for i := 0; i < len(dataset); i++ {
		data := dataset[i]
		if err := dp.Parse(data); err != nil {
			log.Printf("ошибка при парсинге данных: %v", err)
			continue
		}
		info, err := dp.ActionInfo()
		if err != nil {
			log.Printf("ошибка при получении информации о действии: %v", err)
			continue
		}
			continue
		}

		println(info)
	}
}
