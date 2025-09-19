package daysteps

import (
	"fmt"
	"log"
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

	split := strings.Split(datastring, ",")

	if len(split) != 2 {
		return fmt.Errorf("incorrect format of input data: %w", err)
	}

	ds.Steps, err = strconv.Atoi(split[0])
	if err != nil {

		return fmt.Errorf("incorrect format of the number of steps: %w", err)
	}

	if ds.Steps <= 0 {

		return fmt.Errorf("the number of steps must be a positive number")
	}

	ds.Duration, err = time.ParseDuration(split[1])
	if err != nil {

		return fmt.Errorf("incorrect format of duration: %w", err)
	}

	if ds.Duration <= 0 {

		return fmt.Errorf("the duration must be a positive number")
	}

	return nil

}

func (ds DaySteps) ActionInfo() (string, error) {

	distances := spentenergy.Distance(ds.Steps, ds.Height)
	if distances <= 0 {
		return "", fmt.Errorf("distance must be a positive number")
	}

	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {

		log.Println("error calculating calories for walking:", err)
		return "", fmt.Errorf("failed to calculate calories for walking: %w", err)
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, distances, calories), nil
}
