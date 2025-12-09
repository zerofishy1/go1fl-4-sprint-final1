package spentcalories

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

func parseTraining(data string) (int, string, time.Duration, error) {
	parts := strings.Split(data, ",")
	if len(parts) != 3 {
		return 0, "", 0, fmt.Errorf("ожидается 3 части, получено: %d", len(parts))
	}
	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, "", 0, fmt.Errorf("неправильный формат шагов: %v", err)
	}
	if steps <= 0 {
		return 0, "", 0, fmt.Errorf("количество шагов должно быть больше 0")
	}
	activityType := (parts[1])

	timePars, err := time.ParseDuration(parts[2])
	if err != nil {
		return 0, "", 0, fmt.Errorf("неправильный формат времени: %v", err)
	}
	if timePars <= 0 {
		return 0, "", 0, fmt.Errorf("длительность должна быть положительной")
	}
	return steps, activityType, timePars, nil

}

func distance(steps int, height float64) float64 {
	stepLength := height * stepLengthCoefficient

	distanceMeters := float64(steps) * stepLength

	distanceKm := distanceMeters / mInKm

	return distanceKm

}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}
	dist := distance(steps, height)

	hours := duration.Hours()

	if hours == 0 {
		return 0
	}

	return dist / hours
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	steps, activityType, duration, err := parseTraining(data)
	if err != nil {
		log.Println("Ошибка парсинга:", err)
		return "", err
	}

	var distanceKm, speedKmh, calories float64

	switch strings.ToLower(activityType) {
	case "бег":
		distanceKm = distance(steps, height)
		speedKmh = meanSpeed(steps, height, duration)
		calories, err = RunningSpentCalories(steps, weight, height, duration)

	case "ходьба":
		distanceKm = distance(steps, height)
		speedKmh = meanSpeed(steps, height, duration)
		calories, err = WalkingSpentCalories(steps, weight, height, duration)

	default:
		return "", fmt.Errorf("неизвестный тип тренировки: %s", activityType)
	}

	if err != nil {
		log.Println("Ошибка расчета калорий:", err)
		return "", err
	}

	result := fmt.Sprintf(
		"Тип тренировки: %s\n"+
			"Длительность: %.2f ч.\n"+
			"Дистанция: %.2f км.\n"+
			"Скорость: %.2f км/ч\n"+
			"Сожгли калорий: %.2f\n", // ← \n в конце!
		activityType,
		duration.Hours(),
		distanceKm,
		speedKmh,
		calories,
	)

	return result, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("количество шагов должно быть больше 0")
	}
	if weight <= 0 {
		return 0, fmt.Errorf("вес должен быть больше 0")
	}
	if height <= 0 {
		return 0, fmt.Errorf("рост должен быть больше 0")
	}
	if duration <= 0 {
		return 0, fmt.Errorf("длительность должна быть больше 0")
	}
	speed := meanSpeed(steps, height, duration)
	durationM := duration.Minutes()

	calories := (weight * speed * durationM) / 60
	return calories, nil

}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("количество шагов должно быть положительным")
	}
	if weight <= 0 {
		return 0, fmt.Errorf("вес должен быть положительным")
	}
	if height <= 0 {
		return 0, fmt.Errorf("рост должен быть положительным")
	}
	if duration <= 0 {
		return 0, fmt.Errorf("длительность должна быть положительной")
	}

	speed := meanSpeed(steps, height, duration)
	if speed == 0 {
		return 0, fmt.Errorf("невозможно вычислить скорость")
	}

	durationMinutes := duration.Minutes()
	calories := (weight * speed * durationMinutes) / minInH

	calories *= walkingCaloriesCoefficient

	return calories, nil
}
