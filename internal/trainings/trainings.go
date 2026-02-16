package trainings

import (
	"fmt"
	"strings"
	"time"
	"strconv"
	"log"
	
	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	Steps int
	TrainingType string
	Duration time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	// Разделить строку на слайс строк
	parts := strings.Split(datastring, ",")

	// Проверить, чтобы длина слайса была равна 3
	if len(parts) != 3 {
		return fmt.Errorf("неправильный формат данных, ожидается: количество шагов, вид активности, продолжительность")
	}

	// Преобразовать первый элемент слайса в тип int
	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return fmt.Errorf("ошибка преобразования шагов: %w", err)
	}
	if steps <= 0 {
		return fmt.Errorf("количество шагов должно быть больше 0")
	}
	t.Steps = steps

	t.TrainingType = parts[1]

	// Преобразовать третий элемент слайса в time.Duration
	duration, err := time.ParseDuration(parts[2])
	if err != nil {
		return fmt.Errorf("ошибка преобразования длительности: %w", err)
	}
	if duration <= 0 {
		return fmt.Errorf("продолжительность должна быть больше 0")
	}
	t.Duration = duration

	return nil
}

func (t Training) ActionInfo() (string, error) {
	// Вычислить дистанцию
	distance := spentenergy.Distance(t.Steps, t.Height)

	// Вычислить среднюю скорость
	meanSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	// Проверить, какой вид тренировки содержится в структуре
	var calories float64
	var caloriesErr error

	switch t.TrainingType {
	case "Бег", "бег":
		calories, caloriesErr = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	case "Ходьба", "ходьба":
		calories, caloriesErr = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}

	if caloriesErr != nil {
		log.Println(caloriesErr)
		return "", caloriesErr
	}

	result := fmt.Sprintf(
			"Тип тренировки: %s\n"+
			"Длительность: %.2f ч.\n"+
			"Дистанция: %.2f км.\n"+
			"Скорость: %.2f км/ч\n"+
			"Сожгли калорий: %.2f\n",
		t.TrainingType,
		t.Duration.Hours(),
		distance,
		meanSpeed,
		calories,
	)
	return result, nil
}
