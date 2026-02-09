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
	err := errors.New("Incorrect data")

	if steps <= 0 {
		return 0, err
	}
	if weight <= 0 {
		return 0, err
	}
	if height <= 0 {
		return 0, err
	}
	if duration <= 0 {
		return 0, err
	}
	mnSpd := MeanSpeed(steps, height, duration)

	cal := (weight * mnSpd * duration.Minutes()) / minInH

	return cal * walkingCaloriesCoefficient, nil

}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	err := errors.New("Incorrect data")

	if steps <= 0 {
		return 0, err
	}
	if weight <= 0 {
		return 0, err
	}
	if height <= 0 {
		return 0, err
	}
	if duration <= 0 {
		return 0, err
	}
	mnSpd := MeanSpeed(steps, height, duration)

	runCal := (weight * mnSpd * duration.Minutes()) / minInH

	return runCal, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0
	}
	if duration <= 0 {
		return 0
	}

	dist := Distance(steps, height)
	mnSpd := dist / duration.Hours()
	return mnSpd
}

func Distance(steps int, height float64) float64 {
	// TODO: реализовать функцию
	stLeng := height * stepLengthCoefficient
	dist := (stLeng * float64(steps)) / mInKm
	return dist
}
