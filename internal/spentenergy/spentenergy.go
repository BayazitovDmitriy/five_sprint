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
		return 0, errors.New("Неверное количество шагов")
	}
	if weight <= 0 {
		return 0, errors.New("Указан неверный вес")
	}
	if height <= 0 {
		return 0, errors.New("Указан неверный рост")
	}
	if duration <= 0 {
		return 0, errors.New("Неверное время")
	}
	midSpeed := MeanSpeed(steps, height, duration)
	durationMin := duration.Minutes()
	calories := (weight * midSpeed * durationMin) / minInH * walkingCaloriesCoefficient
	return calories, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, errors.New("Неверное количество шагов")
	}
	if weight <= 0 {
		return 0, errors.New("Указан неверный вес")
	}
	if height <= 0 {
		return 0, errors.New("Указан неверный рост")
	}
	if duration <= 0 {
		return 0, errors.New("Неверное время")
	}
	midSpeed := MeanSpeed(steps, height, duration)
	durationMin := duration.Minutes()
	calories := (weight * midSpeed * durationMin) / minInH
	return calories, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if steps <= 0 {
		return 0
	}
	if duration <= 0 {
		return 0
	}
	dist := Distance(steps, height)
	durationHours := duration.Hours()
	speed := dist / durationHours
	return speed
}

func Distance(steps int, height float64) float64 {
	stepLenght := height * stepLengthCoefficient
	dist := (float64(steps) * stepLenght) / mInKm
	return dist
}
