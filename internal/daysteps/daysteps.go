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

func (ds *DaySteps) Parse(datastring string) (err error) {
	// TODO: реализовать функцию
	parts := strings.Split(datastring, ",")

	if len(parts) != 2 {
		return errors.New("неверный формат данных")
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

	durationStr := parts[1]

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

	ds.Steps = steps
	ds.Duration = duration

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	distance := spentenergy.Distance(ds.Steps, ds.Height)

	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", err
	}

	result := fmt.Sprintf(
		"Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		ds.Steps,
		distance,
		calories,
	)

	return result, nil
}
