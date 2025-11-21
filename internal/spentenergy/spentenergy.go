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
		return 0, errors.New("количество шагов меньше 0")
	}

	if weight <= 0 {
		return 0, errors.New("вес меньше или равен 0")
	}

	if height <= 0 {
		return 0, errors.New("рост меньше или равен 0")
	}

	if duration <= 0 {
		return 0, errors.New("продолжительность меньше 0")
	}

	meanSpeed := MeanSpeed(steps, height, duration)

	durationInMinutes := float64(duration.Minutes())

	CaloriesSpent := (weight * meanSpeed * durationInMinutes) / minInH

	return CaloriesSpent * walkingCaloriesCoefficient, nil

}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {

	if steps <= 0 {
		return 0, errors.New("количество шагов меньше 0")
	}

	if weight <= 0 {
		return 0, errors.New("вес меньше или равен 0")
	}

	if height <= 0 {
		return 0, errors.New("рост меньше или равен 0")
	}

	if duration <= 0 {
		return 0, errors.New("продолжительность меньше 0")
	}

	meanSpeed := MeanSpeed(steps, height, duration)

	durationInMinutes := float64(duration.Minutes())

	return (weight * meanSpeed * durationInMinutes) / minInH, nil

}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {

	if steps <= 0 || duration <= 0 {
		return 0
	}

	WayKilometers := Distance(steps, height)

	MiddleSpeed := WayKilometers / float64(duration.Hours())

	return MiddleSpeed

}

func Distance(steps int, height float64) float64 {

	LengthStep := height * stepLengthCoefficient

	WayMeters := float64(steps) * LengthStep

	WayKilometers := WayMeters / float64(mInKm)

	return WayKilometers
}
