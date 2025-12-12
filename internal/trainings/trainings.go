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
		return errors.New("неверный формат данных тренировки")
	}

	stepsStr := parts[0]

	if strings.HasPrefix(stepsStr, " ") || strings.HasSuffix(stepsStr, " ") {
		return errors.New("неверное количество шагов")
	}

	steps, err := strconv.Atoi(stepsStr)
	if err != nil {
		return errors.New("неверное количество шагов")
	}

	if steps <= 0 {
		return errors.New("количество шагов должно быть положительным")
	}

	trainingType := parts[1]

	if strings.HasPrefix(trainingType, " ") || strings.HasSuffix(trainingType, " ") {
		return errors.New("неверный формат данных тренировки")
	}

	durationStr := parts[2]

	if strings.HasPrefix(durationStr, " ") || strings.HasSuffix(durationStr, " ") {
		return errors.New("неверный формат времени")
	}

	duration, err := time.ParseDuration(durationStr)
	if err != nil {
		return errors.New("неверный формат времени")
	}

	if duration <= 0 {
		return errors.New("продолжительность должна быть положительной")
	}

	t.Steps = steps
	t.TrainingType = trainingType
	t.Duration = duration

	return nil
}

func (t Training) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	distance := spentenergy.Distance(t.Steps, t.Height)

	speed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	var calories float64
	var err error

	switch t.TrainingType {
	case "Ходьба":
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	case "Бег":
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	default:
		return "", errors.New("неизвестный тип тренировки")
	}

	if err != nil {
		return "", err
	}

	result := fmt.Sprintf(
		"Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		t.TrainingType,
		t.Duration.Hours(),
		distance,
		speed,
		calories,
	)

	return result, nil
}
