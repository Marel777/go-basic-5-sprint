// Пакет содержит функции для расчёта потраченных калорий при ходьбе и беге.
// Также функции для расчёта средней скорости и дистанции.
// В пакете определены константы с предельными значениями и ошибки.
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

// Предельные константы: испольуются во всех пакетах библиотеки.
const (
	MinHeight   = 0.5                           // Минимальный рост
	MaxHeight   = 3.0                           // Максимальный рост
	MinSteps    = 0                             // Минимальное количество шагов
	MaxSteps    = 100000                        // Максимальное количество шагов
	MinWeight   = 10.0                          // Минимальный вес
	MaxWeight   = 300.0                         // Максимальный вес
	MinDuration = time.Duration(0)              // Минимальная продолжительность
	MaxDuration = time.Duration(24 * time.Hour) // Максимальная продолжительность 1 день
)

// Ошибки: используются во всех пакетах библиотеки.
var (
	ErrStepCount = fmt.Errorf("количество шагов должно быть между %d и %d", MinSteps, MaxSteps)
	ErrDuration  = fmt.Errorf("продолжительность должна быть между %s и %s", MinDuration, MaxDuration)
	ErrWeight    = fmt.Errorf("вес должен быть между %.2f и %.2f", MinWeight, MaxWeight)
	ErrHeight    = fmt.Errorf("рост должен быть между %.2f и %.2f", MinHeight, MaxHeight)
	ErrActivity  = fmt.Errorf("неизвестный тип тренировки")
	ErrInputData = fmt.Errorf("некорректный формат данных")
)

// Расчёт потраченных калорий при ходьбе.
func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	calories, err := RunningSpentCalories(steps, weight, height, duration)
	if err != nil {
		return 0, err
	}
	calories = calories * walkingCaloriesCoefficient
	return calories, nil
}

// Расчёт потраченных калорий при беге.
func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= MinSteps || steps >= MaxSteps {
		return 0, ErrStepCount
	}
	if weight <= MinWeight || weight >= MaxWeight {
		return 0, ErrWeight
	}
	if height <= MinHeight || height >= MaxHeight {
		return 0, ErrHeight
	}
	if duration <= MinDuration || duration >= MaxDuration {
		return 0, ErrDuration
	}
	speed := MeanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()
	calories := (weight * speed * durationInMinutes) / float64(minInH)
	return calories, nil
}

// Расчёт средней скорости.
func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= MinDuration {
		return 0
	}
	if steps <= MinSteps {
		return 0
	}
	distance := Distance(steps, height)
	return distance / duration.Hours()
}

// Расчёт дистанции.
func Distance(steps int, height float64) float64 {
	stepLength := height * stepLengthCoefficient
	walkLength := float64(steps) * stepLength
	return walkLength / float64(mInKm)
}
