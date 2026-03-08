package daysteps

import (
        "fmt"
	"time"
        "errors"
	"strconv"
	"strings"
        "github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
        Steps int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
// Разделяем строку по запятой
	parts := strings.Split(datastring, ",")
	if len(parts) != 2 {
		return errors.New("invalid data format")
}

// Преобразуем количество шагов в int
	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return err
}

        if steps <= 0 {
		return errors.New("invalid steps: must be positive")
}

	ds.Steps = steps

// Преобразуем продолжительность в time.Duration
	duration, err := time.ParseDuration(parts[1])
	if err != nil {
		return err
}

        if duration <= 0 {
	        return errors.New("invalid duration: must be positive")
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
	info := fmt.Sprintf(
		"Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		ds.Steps,
		distance,
		calories,
	)

	return info, nil
}
