package trainings

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	// TODO: добавить поля
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

var (
	ErrInvalidDataFormat = fmt.Errorf("неверный формат данных")
	ErrNoStepsOrDuration = fmt.Errorf("нет шагов или времени")
)

func (t *Training) Parse(datastring string) (err error) {
	// TODO: реализовать функцию
	parts := strings.Split(datastring, ",")
	if len(parts) != 3 {
		return ErrInvalidDataFormat
	}

	stepsStr := strings.TrimSpace(parts[0])
	if stepsStr == "" {
		return ErrNoStepsOrDuration
	}
	steps, err := strconv.Atoi(stepsStr)
	if err != nil || steps <= 0 {
		return fmt.Errorf("некорректное значение шагов: %w", err)
	}

	t.Steps = steps

	activity := strings.TrimSpace(parts[1])
	if activity == "" {
		return fmt.Errorf("нет типа активности")
	}

	t.TrainingType = activity

	durStr := strings.TrimSpace(parts[2])
	if durStr == "" {
		return ErrNoStepsOrDuration
	}
	duration, err := time.ParseDuration(durStr)
	if err != nil || duration <= 0 {
		return fmt.Errorf("некорректное значение времени")
	}

	t.Duration = duration
	return nil
}

func (t Training) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	if t.TrainingType == "Ходьба" {
		calories, err := spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", fmt.Errorf("ошибка при расчете калорий для ходьбы: %w", err)
		}
		dist := spentenergy.Distance(t.Steps, t.Personal.Height)
		speed := dist / t.Duration.Hours()
		return fmt.Sprintf("Тип тренировки: %s\n"+
			"Длительность: %.2f ч.\n"+
			"Дистанция: %.2f км.\n"+
			"Скорость: %.2f км/ч\n"+
			"Сожгли калорий: %.2f\n",
			t.TrainingType, t.Duration.Hours(), dist, speed, calories), nil
	}

	calories, err := spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	if err != nil {
		return "", fmt.Errorf("ошибка при расчете калорий для бега: %w", err)
	}
	if t.TrainingType == "Бег" {
		dist := spentenergy.Distance(t.Steps, t.Personal.Height)
		speed := dist / t.Duration.Hours()
		return fmt.Sprintf("Тип тренировки: %s\n"+
			"Длительность: %.2f ч.\n"+
			"Дистанция: %.2f км.\n"+
			"Скорость: %.2f км/ч\n"+
			"Сожгли калорий: %.2f\n",
			t.TrainingType, t.Duration.Hours(), dist, speed, calories), nil

	}
	return "", fmt.Errorf("неизвестный тип тренировки: %s", t.TrainingType)
}
