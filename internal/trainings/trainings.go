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
	personaldata.Personal
	Steps        int
	TrainingType string
	Duration     time.Duration
}

func (t *Training) Parse(datastring string) (err error) {
	slice := strings.Split(datastring, ",")
	if len(slice) != 3 {
		return errors.New("incorrect string")
	}

	steps, err := strconv.Atoi(slice[0])
	if err != nil {
		return err
	}
	if steps <= 0 {
		return errors.New("incorrect steps")
	}

	time, err := time.ParseDuration(slice[2])
	if err != nil {
		return err
	}
	if time <= 0 {
		return errors.New("incorrect time")
	}

	t.Steps = steps
	t.TrainingType = slice[1]
	t.Duration = time

	return nil
}

func (t Training) ActionInfo() (string, error) {

	var string string

	distance := spentenergy.Distance(t.Steps, float64(t.Height))
	meanSpeed := spentenergy.MeanSpeed(t.Steps, float64(t.Height), t.Duration)

	switch t.TrainingType {
	case "Бег":
		calo, err := spentenergy.RunningSpentCalories(t.Steps, float64(t.Weight), float64(t.Height), t.Duration)
		if err != nil {
			return "", errors.New("неизвестный тип тренировки")
		}
		string = fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, t.Duration.Hours(), distance, meanSpeed, calo)

	case "Ходьба":
		calo, err := spentenergy.WalkingSpentCalories(t.Steps, float64(t.Weight), float64(t.Height), t.Duration)
		if err != nil {
			return "", errors.New("неизвестный тип тренировки")
		}
		string = fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, t.Duration.Hours(), distance, meanSpeed, calo)

	default:
		return "", errors.New("incorrect training")

	}
	return string, nil
}
