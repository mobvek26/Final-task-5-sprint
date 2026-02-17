package trainings

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	// TODO: добавить поля
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	// TODO: реализовать функцию
	parts := strings.Split(datastring, ",")
	if len(parts) != 3 {
		return errors.New("invalid format")
	}
	stepsStr := parts[0]
	if stepsStr != strings.TrimSpace(stepsStr) {
		return errors.New("incorrect step format: extra spaces are detected")
	}

	steps, err := strconv.Atoi(stepsStr)
	if err != nil {
		return fmt.Errorf("step conversion error: %w", err)
	}
	if steps <= 0 {
		return errors.New("steps count must be greater than 0")
	}
	t.Steps = steps
	t.TrainingType = strings.TrimSpace(parts[1])
	durationStr := strings.TrimSpace(parts[2])
	duration, err := time.ParseDuration(durationStr)
	if err != nil {
		return fmt.Errorf("invalid duration format: %w", err)
	}
	if duration <= 0 {
		return errors.New("duration must be greter than 0")
	}
	t.Duration = duration
	return nil
}

func (t Training) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	height := t.Height
	weight := t.Weight

	distance := spentenergy.Distance(t.Steps, height)
	averageSpeed := spentenergy.MeanSpeed(t.Steps, height, t.Duration)

	var calories float64
	var err error

	switch t.TrainingType {
	case "Бег":
		calories, err = spentenergy.RunningSpentCalories(t.Steps, weight, height, t.Duration)
	case "Ходьба":
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, weight, height, t.Duration)
	default:
		return "", errors.New("неизвестный тип тренировки")

	}
	if err != nil {
		return "", err
	}
	info := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, t.Duration.Hours(), distance, averageSpeed, calories)

	return info, nil
}
