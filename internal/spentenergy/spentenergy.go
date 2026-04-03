package spentenergy

import (
	"fmt"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

var (
	ErrInvalidDataFormat = fmt.Errorf("invalid data format")
	ErrNoStepsOrDuration = fmt.Errorf("no steps or time")
)

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0, fmt.Errorf("wrong number of steps")
	}
	if duration <= 0 {
		return 0, fmt.Errorf("Wrong time")
	}
	if weight <= 0 {
		return 0, fmt.Errorf("wrong weight")
	}
	if height <= 0 {
		return 0, fmt.Errorf("wrong height")
	}

	speed := MeanSpeed(steps, height, duration)
	calories := (weight * speed * duration.Minutes()) / minInH
	calories = calories * walkingCaloriesCoefficient
	return calories, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0, fmt.Errorf("wrong number of steps")
	}
	if duration <= 0 {
		return 0, fmt.Errorf("Wrong time")
	}
	if weight <= 0 {
		return 0, fmt.Errorf("wrong weight")
	}
	if height <= 0 {
		return 0, fmt.Errorf("wrong height")
	}
	speed := MeanSpeed(steps, height, duration)
	calories := (weight * speed * duration.Minutes()) / minInH
	return calories, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию
	if duration <= 0 || steps <= 0 {
		return 0
	}
	return Distance(steps, height) / (duration.Minutes() / minInH)
}

func Distance(steps int, height float64) float64 {
	// TODO: реализовать функцию

	if height <= 0 || steps <= 0 {
		return 0
	}
	stepLength := height * stepLengthCoefficient
	return float64(steps) * stepLength / mInKm
}
