package spentcalories

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	lenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

func parseTraining(data string) (int, string, time.Duration, error) {
	dataSlise := strings.Split(data, ",")
	if len(dataSlise) != 3 {
		return 0, "", 0, fmt.Errorf("неверное значение")
	}

	numberSteps, err := strconv.Atoi(dataSlise[0])
	if err != nil {
		return 0, "", 0, fmt.Errorf("неверное колличество шагов")
	}
	if numberSteps <= 0 {
		return 0, "", 0, fmt.Errorf("неверное колличество шагов")
	}

	timeWalking, err := time.ParseDuration(dataSlise[2])
	if err != nil {
		return 0, "", 0, fmt.Errorf("неверное время")
	}
	if timeWalking <= 0{
		return 0, "", 0, fmt.Errorf("неверное время")
	}

	return numberSteps, dataSlise[1], timeWalking, nil
}

func distance(steps int, height float64) float64 {
	lenStep := stepLengthCoefficient * height

	distance := float64(steps) * lenStep
	distance = distance / mInKm
	return distance
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	t := duration.Seconds()
	if t <= 0 {
		return 0
	}

	distanceActiv := distance(steps, height)

	tHours := duration.Hours()

	averageSpeed := distanceActiv / tHours
	return averageSpeed
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	numberSteps, activity, timeTraining, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}
	switch activity {
	case "Бег":
		calories, err := RunningSpentCalories(numberSteps, weight, height, timeTraining)
		if err != nil {
			log.Println(err)
			return "", err
		}
		distanceRun := distance(numberSteps, height)
		averageSpeed := meanSpeed(numberSteps, height, timeTraining)

		return fmt.Sprintf("Тип тренировки: %v\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
			activity, timeTraining.Hours(), distanceRun, averageSpeed, calories), nil
	case "Ходьба":
		calories, err := WalkingSpentCalories(numberSteps, weight, height, timeTraining)
		if err != nil {
			log.Println(err)
			return "", err
		}
		distanceRun := distance(numberSteps, height)
		averageSpeed := meanSpeed(numberSteps, height, timeTraining)

		return fmt.Sprintf("Тип тренировки: %v\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
			activity, timeTraining.Hours(), distanceRun, averageSpeed, calories), nil
	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("неверное количество шагов")
	}
	if weight <= 0 || height <= 0 {
		return 0, fmt.Errorf("неверное числовое значение веса или роста")
	}
	if duration <= 0 {
		return 0, fmt.Errorf("неверное время")
	}

	averageSpeed := meanSpeed(steps, height, duration)

	tMinets := duration.Minutes()

	calories := (weight * averageSpeed * tMinets) / minInH

	return calories, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("неверное количество шагов")
	}
	if weight <= 0 {
		return 0, fmt.Errorf("неверное значение веса")
	}
	if height <= 0 {
		return 0, fmt.Errorf("неверное значение роста")
	}
	if duration <= 0 {
		return 0, fmt.Errorf("неверное время")
	}

	averageSpeed := meanSpeed(steps, height, duration)

	timeMinets := duration.Minutes()

	calories := (weight * averageSpeed * timeMinets) / minInH

	caloriesOnWalking := calories * walkingCaloriesCoefficient

	return caloriesOnWalking, nil
}
