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
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0, errors.New("incorrect steps")
	}
	if duration <= 0 {
		return 0, errors.New("incorrect duration")
	}
	if height <= 0 {
		return 0, errors.New("incorrect height")
	}
	if weight <= 0 {
		return 0, errors.New("incorrect weight")
	}

	speed := MeanSpeed(steps, height, duration)
	calo := (weight * speed * duration.Minutes()) / minInH

	calo *= walkingCaloriesCoefficient

	return calo, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0, errors.New("incorrect steps")
	}
	if duration <= 0 {
		return 0, errors.New("incorrect duration")
	}
	if height <= 0 {
		return 0, errors.New("incorrect height")
	}
	if weight <= 0 {
		return 0, errors.New("incorrect weight")
	}

	speed := MeanSpeed(steps, height, duration)
	calo := (weight * speed * duration.Minutes()) / minInH

	return calo, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию
	if steps < 0 {
		return 0
	}

	if duration <= 0 {
		return 0
	}

	distance := Distance(steps, height)
	meanSpeed := distance / duration.Hours()

	return meanSpeed
}

func Distance(steps int, height float64) float64 {
	// TODO: реализовать функцию
	distance := (height * stepLengthCoefficient) * float64(steps)
	distance /= mInKm
	return distance
}
