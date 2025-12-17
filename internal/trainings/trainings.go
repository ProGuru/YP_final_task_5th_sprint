// Структура содержит все необходимые данные о тренировке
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
	// TODO: добавить поля
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	// TODO: реализовать функцию
	parts := strings.Split(datastring, ",")
	if len(parts) != 3 {
		log.Println("parsing problem")
		return fmt.Errorf("parsing problem")
	}

	t.Steps, err = strconv.Atoi(parts[0])
	if err != nil {
		return fmt.Errorf("parsing problem: %w", err)
	}
	if t.Steps <= 0 {
		return fmt.Errorf("number lower or equal zero")
	}

	t.TrainingType = strings.TrimSpace(parts[1])
	if t.TrainingType == "" {
		return fmt.Errorf("тип тренировки не может быть пустым")
	}

	t.Duration, err = time.ParseDuration(parts[2])
	if err != nil {
		return fmt.Errorf("parsing time problem: %w", err)
	}
	if t.Duration <= 0 {
		return fmt.Errorf("negative or zero duration of activity")
	}

	return nil
}

func (t Training) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	distance := spentenergy.Distance(t.Steps, t.Height)
	meanSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	var calories float64
	var err error
	switch t.TrainingType {
	case "Бег":
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", fmt.Errorf("problem while calculate calories occur: %w", err)
		}
	case "Ходьба":
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", fmt.Errorf("problem while calculate calories occur: %w", err)
		}
	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}

	return fmt.Sprintf(
		"Тип тренировки: %s\n"+
			"Длительность: %.2f ч.\n"+
			"Дистанция: %.2f км.\n"+
			"Скорость: %.2f км/ч\n"+
			"Сожгли калорий: %.2f\n",
		t.TrainingType, t.Duration.Hours(), distance, meanSpeed, calories), nil
}
