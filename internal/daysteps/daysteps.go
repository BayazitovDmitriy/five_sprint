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
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	line := strings.Split(datastring, ",")
	if len(line) != 2 {
		return errors.New("неверный формат")
	}
	steps, err := strconv.Atoi(line[0])
	if err != nil {
		return err
	}
	if steps <= 0 {
		return errors.New("неверные шаги")
	}
	ds.Steps = steps
	duration, err := time.ParseDuration(line[1])
	if err != nil {
		return err
	}
	if duration <= 0 {
		return errors.New("неверное время")
	}
	ds.Duration = duration
	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	distance := spentenergy.Distance(ds.Steps, ds.Personal.Height)
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Personal.Weight, ds.Personal.Height, ds.Duration)
	if err != nil {
		return "", err
	}
	line := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, distance, calories)
	return line, nil
}
