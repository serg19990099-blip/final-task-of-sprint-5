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

	pars := strings.Split(datastring, ",")

	if len(pars) != 2 {
		err := errors.New("Incorrect slice length")
		return err
	}

	//Преобразовываем количество шагов в int
	stps, err := strconv.Atoi(pars[0])
	if err != nil {
		err := errors.New("Incorrect conversion")
		return err
	}
	if stps <= 0 {
		err := errors.New("The value of the steps is negative or = 0")
		return err
	}
	ds.Steps = stps

	// Парсинг времени
	tim, err := time.ParseDuration(pars[1])

	if err != nil {
		err := errors.New("Incorrect conversion")
		return err
	}

	if tim <= 0 {
		err := errors.New("The value of the time is negative or = 0")
		return err
	}
	ds.Duration = tim
	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	// TODO: реализовать функцию

	dist := spentenergy.Distance(ds.Steps, ds.Height)

	if dist <= 0 {
		err := errors.New("Var dist <= 0")
		return "", err
	}
	dStepsCal, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)

	if err != nil {
		return "", err
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, dist, dStepsCal), nil

}
