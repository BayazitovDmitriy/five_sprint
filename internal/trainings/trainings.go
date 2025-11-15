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
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	line := strings.Split(datastring, ",")
	if len(line) != 3 {
		return errors.New("неверный формат")

	}
	steps, err := strconv.Atoi(line[0])
	if err != nil {
		return err
	}
	if steps <= 0 {
		return errors.New("неверные шаги")
	}
	t.Steps = steps
	t.TrainingType = line[1]

	duration, err := time.ParseDuration(line[2])
	if err != nil {
		return err
	}
	if duration <= 0 {
		return errors.New("неверное время")
	}
	t.Duration = duration
	return nil
}

func (t Training) ActionInfo() (string, error) {
	// проверка шагов
	if t.Steps <= 0 {
		return "", errors.New("неверное количество шагов")
	}
	// проверка роста
	if t.Personal.Height <= 0 {
		return "", errors.New("неверный рост")
	}
	distance := spentenergy.Distance(t.Steps, t.Personal.Height)
	if distance <= 0 {
		return "", errors.New("неверная дистанция")
	}
	// проверка времение
	if t.Duration <= 0 {
		return "", errors.New("неверное время")
	}
	midSpeed := spentenergy.MeanSpeed(t.Steps, t.Personal.Height, t.Duration)
	if midSpeed <= 0 {
		return "", errors.New("неверная скорость")
	}
	// проверка веса
	if t.Personal.Weight <= 0 {
		return "", errors.New("неверный вес")
	}
	switch t.TrainingType {
	case "Ходьба":
		calories, err := spentenergy.WalkingSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
		if err != nil {
			return "", err
		}
		trainingInfo := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, t.Duration.Hours(), distance, midSpeed, calories)
		return trainingInfo, nil
	case "Бег":
		calories, err := spentenergy.RunningSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
		if err != nil {
			return "", err
		}
		trainingInfo := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, t.Duration.Hours(), distance, midSpeed, calories)
		return trainingInfo, nil
	default:
		return "", errors.New("неизвестный тип тренировки")
	}

}
