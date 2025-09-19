package spentenergy

import (
	"fmt"
	"time"
)

const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60.0 // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {

	if steps <= 0 {
		return 0, fmt.Errorf("the number of steps must be a positive number")
	}

	if weight <= 0 {
		return 0, fmt.Errorf("the weight must be a positive number")
	}

	if height <= 0 {
		return 0, fmt.Errorf("the height  must be a positive number")
	}

	if duration <= 0 {
		return 0, fmt.Errorf("the duration must be a positive number")
	}

	speed := MeanSpeed(steps, height, duration)

	durationMinutes := duration.Minutes()
	baseCalories := (weight * speed * durationMinutes) / minInH
	calories := baseCalories * walkingCaloriesCoefficient
	return calories, nil

}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {

	if steps <= 0 {
		return 0, fmt.Errorf("the number of steps must be a positive number")
	}

	if weight <= 0 {
		return 0, fmt.Errorf("the weight must be a positive number")
	}

	if height <= 0 {
		return 0, fmt.Errorf("the height  must be a positive number")
	}

	if duration <= 0 {
		return 0, fmt.Errorf("the duration must be a positive number")
	}

	speed := MeanSpeed(steps, height, duration)

	durationMinutes := duration.Minutes()
	calories := (weight * speed * durationMinutes) / minInH
	return calories, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {

	if duration <= 0 {
		return 0
	}

	distances := Distance(steps, height)

	hours := duration.Hours()
	speed := distances / hours

	return speed
}

func Distance(steps int, height float64) float64 {

	lenSteps := height * stepLengthCoefficient
	meters := float64(steps) * lenSteps
	kilometers := meters / mInKm

	return kilometers

}
