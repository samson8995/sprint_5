package daysteps

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	// TODO: добавить поля
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	// TODO: реализовать функцию
	parts := strings.Split(datastring, ",")
	if len(parts) != 2 {
		return fmt.Errorf("неверный формат данных: ожидается две части")
	}
	stepsStr := parts[0]

	if strings.ContainsAny(stepsStr, " \t") {
		return fmt.Errorf("неверный формат данных: пробелы в количестве шагов")
	}
	steps, err := strconv.Atoi(stepsStr)
	ds.Steps = steps
	if err != nil {

		if strings.HasPrefix(stepsStr, "+") {
			steps, err = strconv.Atoi(stepsStr[1:])
		}
		if err != nil {
			return fmt.Errorf("некорректное значение шагов: %w", err)
		}
	}
	if steps <= 0 {
		return fmt.Errorf("количество шагов должно быть положительным")
	}

	durStr := parts[1]
	if strings.ContainsAny(durStr, " \t") {
		return fmt.Errorf("неверный формат данных: пробелы в продолжительности")
	}
	duration, err := time.ParseDuration(durStr)
	if err != nil {
		return fmt.Errorf("некорректное значение времени: %w", err)
	}
	if duration <= 0 {
		return fmt.Errorf("продолжительность должна быть положительной")
	}

	ds.Duration = duration

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	if ds.Steps <= 0 {
		return "", fmt.Errorf("количество шагов должно быть положительным")
	}
	dist := spentenergy.Distance(ds.Steps, ds.Personal.Height)
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Personal.Weight, ds.Personal.Height, ds.Duration)
	if err != nil {
		return "", fmt.Errorf("ошибка при расчете калорий: %w", err)
	}
	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, dist, calories), nil
}
