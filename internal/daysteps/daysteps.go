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
	personaldata.Personal
	Steps int
	Duration time.Duration
}

func (ds *DaySteps) Parse(datastring string) (err error) {

	dataArr := strings.Split(datastring, ",")

	if len(dataArr) != 2 {
		return errors.New("некорректный формат данных")
	}

	steps, err := strconv.Atoi(dataArr[0])

	if err != nil {
		return errors.New("некорректный формат данных для steps")
	}

	if steps <= 0 {
		return errors.New("значение steps должно быть больше 0")
	}

	ds.Steps = steps

	duration, err := time.ParseDuration(dataArr[1])

	if err != nil {
		return errors.New("некорректный формат данных для duration")
	}

	if duration <= 0 {
		return errors.New("значение duration должно быть больше 0")
	}

	ds.Duration = duration

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	
	distance := spentenergy.Distance(ds.Steps, ds.Height)
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)

	if err != nil {
		return "", err
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, distance, calories), nil
}
