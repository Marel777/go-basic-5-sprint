// В пакете функционал по разбору входящей строки с данными о тренировках
// и формирование информации о них.
//
// Ошибки и константы определены в пакете spentenergy.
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

// Возможные типы тренировки.
const (
	activityWalking = "Ходьба"
	activityRunning = "Бег"
)

// Данные о тренировках.
type Training struct {
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

// Разбор входящей строки с данными о тренировках и запись в структуру.
func (t *Training) Parse(datastring string) (err error) {
	dataSlice := strings.Split(datastring, ",")
	if len(dataSlice) != 3 {
		return spentenergy.ErrInputData
	}
	stepCount, err := strconv.Atoi(dataSlice[0])
	if err != nil {
		return fmt.Errorf("invalid steps format: %w", err)
	}
	if stepCount <= spentenergy.MinSteps || stepCount >= spentenergy.MaxSteps {
		return spentenergy.ErrStepCount
	}

	activityType := dataSlice[1]

	duration, err := time.ParseDuration(dataSlice[2])
	if err != nil {
		return err
	}
	if duration <= spentenergy.MinDuration || duration >= spentenergy.MaxDuration {
		return spentenergy.ErrDuration
	}
	t.Steps = stepCount
	t.TrainingType = activityType
	t.Duration = duration
	return nil
}

// Формирует и возвращает строку с данными о тренировке и ошибку.
func (t Training) ActionInfo() (string, error) {
	var calories float64
	var err error

	switch t.TrainingType {
	case activityWalking:
		calories, err = spentenergy.WalkingSpentCalories(t.Steps,
			t.Weight,
			t.Height,
			t.Duration)
		if err != nil {
			log.Println(err)
			return "", err
		}
	case activityRunning:
		calories, err = spentenergy.RunningSpentCalories(t.Steps,
			t.Weight,
			t.Height,
			t.Duration)
		if err != nil {
			log.Println(err)
			return "", err
		}
	default:
		return "", spentenergy.ErrActivity

	}
	distance := spentenergy.Distance(t.Steps, t.Height)
	speed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	res := fmt.Sprintf("Тип тренировки: %s\n", t.TrainingType)
	res += fmt.Sprintf("Длительность: %.2f ч.\n", t.Duration.Hours())
	res += fmt.Sprintf("Дистанция: %.2f км.\n", distance)
	res += fmt.Sprintf("Скорость: %.2f км/ч\n", speed)
	res += fmt.Sprintf("Сожгли калорий: %.2f\n", calories)
	return res, nil
}
