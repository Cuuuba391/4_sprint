package daysteps

import (
	"fmt"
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

	s := strings.Split(data, ",")
	if len(s) != 2 {
		return 0, 0, fmt.Errorf("invalid data format: %s", data)
	}

	steps, err := strconv.Atoi(s[0])
	if err != nil {
		return 0, 0, fmt.Errorf("invalid steps value: %w", err)
	}
	if steps <= 0 {
		return 0, 0, fmt.Errorf("invalid steps value: %d", steps)
	}
	duration, err := time.ParseDuration(s[1])
	if err != nil {
		return 0, 0, fmt.Errorf("invalid duration value: %w", err)
	}
	if duration <= 0 {
		return 0, 0, fmt.Errorf("invalid duration value: %v", duration)
	}
	return steps, duration, nil

}

func DayActionInfo(data string, weight, height float64) string {
	steps, duration, err := parsePackage(data)
	if err != nil {
		fmt.Println(err)
		return ""
	}
	if steps <= 0 {
		return ""
	}

	distance := (float64(steps) * stepLength) / mInKm
	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	if err != nil {
		fmt.Println(err)
		return ""
	}
	svodka := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", steps, distance, calories)
	return svodka
}
