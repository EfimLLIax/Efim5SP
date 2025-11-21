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

	str := strings.Split(datastring, ",")

	if len(str) != 3 {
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

	t.Steps = numberOfSteps

	t.TrainingType = str[1]

	durationOfTheActivity, err := time.ParseDuration(str[2])

	if err != nil {
		return
	}

	if durationOfTheActivity <= 0 {
		err = errors.New("продолжительность равно или меньше нуля")
		return
	}

	t.Duration = durationOfTheActivity

	err = nil

	return
}

func (t Training) ActionInfo() (string, error) {

	distance := spentenergy.Distance(t.Steps, t.Personal.Height)

	meanSpeed := spentenergy.MeanSpeed(t.Steps, t.Personal.Height, t.Duration)

	switch t.TrainingType {
	case "Бег":
		RunningSpentCalories, err := spentenergy.RunningSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)

		if err != nil {
			return "", err
		}

		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
			t.TrainingType, float64(t.Duration.Hours()), distance, meanSpeed, RunningSpentCalories), nil

	case "Ходьба":
		WalkingSpentCalories, err := spentenergy.WalkingSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)

		if err != nil {
			return "", err
		}

		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
			t.TrainingType, float64(t.Duration.Hours()), distance, meanSpeed, WalkingSpentCalories), nil

	default:
		return "", errors.New("неизвестный тип тренировки")
	}

}
