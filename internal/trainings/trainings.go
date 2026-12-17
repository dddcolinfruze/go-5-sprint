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
	Steps int
	TrainingType string
	Duration time.Duration
}

func (t *Training) Parse(datastring string) (err error) {
	dataArr := strings.Split(datastring, ",")
	if len(dataArr) != 3 {
		return errors.New("некорректный формат данных")
	}

	steps, err := strconv.Atoi(dataArr[0])

	if err != nil {
		return errors.New("некорректный формат данных для steps")
	}

	if steps <= 0 {
		return errors.New("значение steps должно быть больше 0")
	}

	t.Steps = steps

	t.TrainingType = dataArr[1]

	duration, err := time.ParseDuration(dataArr[2])

	if err != nil {
		return errors.New("некорректный формат данных для duration")
	}

	if duration <= 0 {
		return errors.New("значение duration должно быть больше 0")
	}

	t.Duration = duration

	return nil
}

func (t Training) ActionInfo() (string, error) {

	distance := spentenergy.Distance(t.Steps, t.Height)
	speed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
	var calories float64

	switch t.TrainingType {
	
		case "Ходьба": 

			cl, err := spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)

			if err != nil {
				return "", err
			}

			calories = cl

		case "Бег":

			cl, err := spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)

			if err != nil {
				return "", err
			}

			calories = cl

		default: 
			return "", errors.New("неизвестный тип тренировки")
	
	}

	return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, t.Duration.Hours(), distance, speed, calories), nil
}
