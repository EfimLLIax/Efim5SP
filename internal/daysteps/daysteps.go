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

	str := strings.Split(datastring, ",")

	if len(str) != 2 {
		err = errors.New("длина слайса не равна двум")
		return
	}

	numberOfSteps, err := strconv.Atoi(str[0])
	if err != nil {
		return
	}

	if numberOfSteps <= 0 {
		err = errors.New("количество шагов меньше или равно нулю")
		return
	}

	ds.Steps = numberOfSteps

	durationOfTheActivity, err := time.ParseDuration(str[1])

	if err != nil {
		return
	}

	if durationOfTheActivity <= 0 {
		err = errors.New("продолжительность равно или меньше нуля")
		return
	}

	ds.Duration = durationOfTheActivity

	err = nil

	return

}

func (ds DaySteps) ActionInfo() (string, error) {

	distance := spentenergy.Distance(ds.Steps, ds.Personal.Height)

	WalkingSpentCalories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Personal.Weight, ds.Personal.Height, ds.Duration)

	if err != nil {
		return "", err
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		ds.Steps, distance, WalkingSpentCalories), nil

}
