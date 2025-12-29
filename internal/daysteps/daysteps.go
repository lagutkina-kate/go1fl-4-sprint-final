package daysteps

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/spentcalories"
)

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

func parsePackage(data string) (int, time.Duration, error) {
	var t time.Duration

	dataSlise := strings.Split(data, ",")
	if len(dataSlise) != 2 {
		return 0, t, fmt.Errorf("неверное числовое значение")
	}
	numSteps, err := strconv.Atoi(dataSlise[0])
	if err != nil {
		return 0, 0, fmt.Errorf("неверное колличество шагов")
	}
	if numSteps <= 0 {
		return 0, 0, fmt.Errorf("неверное колличество шагов")
	}

	timeWalking, err := time.ParseDuration(dataSlise[1])
	if err != nil {
		return 0, 0, fmt.Errorf("неверное время")
	}
	if timeWalking <= 0 {
		return 0, 0, fmt.Errorf("неверное время")
	}

	return numSteps, timeWalking, nil
}

func DayActionInfo(data string, weight, height float64) string {
	numbSteps, timeW, err := parsePackage(data)
	if err != nil {
		log.Println(err)
		return ""
	}
	if numbSteps <= 0 {
		return ""
	}

	distance := float64(numbSteps) * stepLength
	distance = distance / mInKm

	calories, err := spentcalories.WalkingSpentCalories(numbSteps, weight, height, timeW)
	if err != nil {
		return ""
	}

	return fmt.Sprintf("Количество шагов: %v.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", numbSteps, distance, calories)
}
