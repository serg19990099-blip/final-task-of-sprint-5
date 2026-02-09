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
	// Парсим данные
	pars := strings.Split(datastring, ",")

	// Проверяем длину слайса
	if len(pars) != 3 {
		err := errors.New("Incorrect slice length")
		return err
	}

	// Парсим шаги
	stps, err := strconv.Atoi(pars[0])
	if err != nil {
		err := errors.New("Incorrect conversion")
		return err
	}
	if stps <= 0 {
		err := errors.New("The value of the steps is negative or = 0")
		return err
	}
	// Сохраняем значение шагов в структуру
	t.Steps = stps

	// Сохраняем значение типа тренировки в структуру
	typTr := pars[1]
	t.TrainingType = typTr

	// Парсим время
	tim, err := time.ParseDuration(pars[2])
	if err != nil {
		err := errors.New("Incorrect conversion")
		return err
	}
	if tim <= 0 {
		err := errors.New("The value of the time is negative or = 0")
		return err
	}
	// Сохраняем значение времени тренировки в структуру
	t.Duration = tim
	return nil
}

func (t Training) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	dist := spentenergy.Distance(t.Steps, t.Height)
	if dist <= 0 {
		err := errors.New("Incorrect distance")
		return "", err
	}
	mnSpd := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
	if mnSpd <= 0 {
		err := errors.New("Incorrect mean speed")
		return "", err
	}

	var calories float64
	var calErr error

	switch t.TrainingType {
	case "Бег":
		calories, calErr = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	case "Ходьба":
		calories, calErr = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	default:
		return "", fmt.Errorf("неизвестный тип тренировки: %s", t.TrainingType)
	}

	if calErr != nil {
		return "", calErr
	}

	return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, t.Duration.Hours(), dist, mnSpd, calories), nil
}
