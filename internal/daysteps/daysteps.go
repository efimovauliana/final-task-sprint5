package daysteps

import (
	"fmt"
	"strconv"
	"strings"
	"time"
	
	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	Steps int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	// Разделить строку на слайс строк
	parts := strings.Split(datastring, ",")

	// Проверить, чтобы длина слайса была равна 2
	if len(parts) != 2 {
		return fmt.Errorf("неправильный формат данных, ожидается: количество шагов, продолжительность")
	}

	// Преобразовать первый элемент слайса в тип int
	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return fmt.Errorf("ошибка преобразования шагов: %w", err)
	}
	if steps <= 0 {
		return fmt.Errorf("количество шагов должно быть больше 0")
	}
	ds.Steps = steps

	// Преобразовать третий элемент слайса в time.Duration
	duration, err := time.ParseDuration(parts[1])
	if err != nil {
		return fmt.Errorf("ошибка преобразования продолжительности: %w", err)
	}
	if duration <= 0 {
		return fmt.Errorf("продолжительность дожна быть больше 0")
	}
	ds.Duration = duration

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	// Дистанция
	distance := spentenergy.Distance(ds.Steps, ds.Height)

	// Количество сожжённых калорий
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", fmt.Errorf("ошибка расчета калорий: %w", err)
	}

	result := fmt.Sprintf(
			"Количество шагов: %d.\n"+
			"Дистанция составила %.2f км.\n"+
			"Вы сожгли %.2f ккал.\n",
		ds.Steps,
		distance,
		calories,
	)
	return result, nil
}
