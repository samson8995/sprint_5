package actioninfo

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
			continue
		}
		info, err := dp.ActionInfo()
		if err != nil {
			continue
		}

		println(info)
	}
}
