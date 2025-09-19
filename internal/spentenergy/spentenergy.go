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

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("the number of steps is zero")
	}
	if weight <= 0 {
		return 0, fmt.Errorf("weight is zero")
	}
	if height <= 0 {
		return 0, fmt.Errorf("height is zero")
	}
	if duration <= 0 {
		return 0, fmt.Errorf("the duration of the running is zero")
	}

	meanSpeed := MeanSpeed(steps, height, duration)

	duration = time.Duration(duration.Minutes())

	calories := ((weight * meanSpeed * float64(duration)) / minInH) * walkingCaloriesCoefficient

	return calories, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("the number of steps is zero")
	}
	if weight <= 0 {
		return 0, fmt.Errorf("weight is zero")
	}
	if height <= 0 {
		return 0, fmt.Errorf("height is zero")
	}
	if duration <= 0 {
		return 0, fmt.Errorf("the duration of the running is zero")
	}

	meanSpeed := MeanSpeed(steps, height, duration)

	duration = time.Duration(duration.Minutes())

	calories := (weight * meanSpeed * float64(duration)) / minInH

	return calories, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}

	distance := Distance(steps, height)

	meanSpeed := distance / duration.Hours()

	return meanSpeed
}

func Distance(steps int, height float64) float64 {
	strideLength := height * stepLengthCoefficient
	distance := float64(steps) * strideLength
	distance /= mInKm
	return distance
}
