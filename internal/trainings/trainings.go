package trainings

import (
	"fmt"
	"log"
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

	split := strings.Split(datastring, ",")

	if len(split) != 3 {
		return fmt.Errorf("incorrect format of input data: %w", err)
	}

	t.Steps, err = strconv.Atoi(split[0])
	if err != nil {

		return fmt.Errorf("incorrect format of the number of steps: %w", err)
	}
	if t.Steps <= 0 {

		return fmt.Errorf("the number of steps must be a positive number")
	}

	t.TrainingType = split[1]

	t.Duration, err = time.ParseDuration(split[2])
	if err != nil {

		return fmt.Errorf("incorrect format of duration: %w", err)
	}
	if t.Duration <= 0 {

		return fmt.Errorf("the duration must be a positive number")
	}

	return nil

}

func (t Training) ActionInfo() (string, error) {

	distances := spentenergy.Distance(t.Steps, t.Height)

	if distances <= 0 {
		return "", fmt.Errorf("distance must be a positive number")
	}

	speed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	if speed <= 0 {
		return "", fmt.Errorf("speed must be a positive number")
	}

	var finalCalories float64
	var err error

	switch t.TrainingType {
	case "Бег":

		finalCalories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)

		if err != nil {

			log.Println("error calculating calories for running:", err)
			return "", fmt.Errorf("failed to calculate calories for running: %w", err)
		}

	case "Ходьба":

		finalCalories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)

		if err != nil {
			log.Println("error calculating calories for walking:", err)
			return "", fmt.Errorf("failed to calculate calories for walking: %w", err)
		}

	default:

		return "", fmt.Errorf("unknown type of training")

	}
	return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, t.Duration.Hours(), distances, speed, finalCalories), nil

}
