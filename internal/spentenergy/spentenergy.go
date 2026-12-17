package spentenergy

import (
	"errors"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, errors.New("значение steps должно быть больше 0")
	}
	if duration <= 0 {
		return 0, errors.New("значение duration должно быть больше 0")
	}
	if height <= 0 {
		return 0, errors.New("значение height должно быть больше 0")
	}
	if weight <= 0 {
		return 0, errors.New("значение weight должно быть больше 0")
	}
	meanSpeed := MeanSpeed(steps, height, duration) 
	duratuonInMin := duration.Minutes()
	calories := (weight * meanSpeed * duratuonInMin) / minInH
	return calories * walkingCaloriesCoefficient, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, errors.New("значение steps должно быть больше 0")
	}
	if duration <= 0 {
		return 0, errors.New("значение duration должно быть больше 0")
	}
	if height <= 0 {
		return 0, errors.New("значение height должно быть больше 0")
	}
	if weight <= 0 {
		return 0, errors.New("значение weight должно быть больше 0")
	}
	meanSpeed := MeanSpeed(steps, height, duration) 
	duratuinInMin := duration.Minutes()
	return (weight * meanSpeed * duratuinInMin) / minInH, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if steps <= 0 || duration <= 0 {
		return 0
	}
	distance := Distance(steps, height)
	durationHours := duration.Hours()
	return distance / durationHours
}

func Distance(steps int, height float64) float64 {
	stepLength := height * stepLengthCoefficient
	ditanceM := float64(steps) * stepLength
	return ditanceM / mInKm
}
