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
			log.Printf("error while parsing data: %v", err)
			continue
		}
		info, err := dp.ActionInfo()
		if err != nil {
			log.Printf("error getting action information: %v", err)
			continue
		}

		println(info)
	}
}
