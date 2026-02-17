package daysteps

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	// TODO: добавить поля
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) error {
	// TODO: реализовать функцию
	parts := strings.Split(datastring, ",")
	if len(parts) != 2 {
		return errors.New("invalid format: expected 'steps,duration'")
	}
	stepsStr := parts[0]
	if stepsStr != strings.TrimSpace(stepsStr) {
		return errors.New("incorrect step format: extra spaces are detected")
	}

	steps, err := strconv.Atoi(stepsStr)
	if err != nil {
		return fmt.Errorf("invalid steps count format: %w", err)
	}
	if steps <= 0 {
		return errors.New("steps must be greater than 0")
	}
	ds.Steps = steps
	durationStr := strings.TrimSpace(parts[1])
	if durationStr == "" {
		return errors.New("duration cannot be empty")
	}

	durationVal, err := time.ParseDuration(durationStr)
	if err != nil {
		return fmt.Errorf("invalid duration format: %w", err)
	}
	if durationVal <= 0 {
		return errors.New("duration must be greter than 0")
	}

	ds.Duration = durationVal
	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	distance := spentenergy.Distance(ds.Steps, ds.Height)
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", err
	}
	result := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, distance, calories)
	return result, nil
}
