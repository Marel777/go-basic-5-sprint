// Функционал по разбору строки с данными о прогулках
// и формирование строки с информацией о них.
//
// Ошибки и константы определены в пакете spentenergy.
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

// Данных о прогулках.
type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

// Разбор входящей строки с данными о прогулках и запись в структуру.
func (ds *DaySteps) Parse(datastring string) (err error) {
	dataSlice := strings.Split(datastring, ",")
	if len(dataSlice) != 2 {
		return spentenergy.ErrInputData
	}
	stepCount, err := strconv.Atoi(dataSlice[0])
	if err != nil {
		return fmt.Errorf("invalid steps format: %w", err)
	}
	if stepCount <= spentenergy.MinSteps || stepCount >= spentenergy.MaxSteps {
		return spentenergy.ErrStepCount
	}
	duration, err := time.ParseDuration(dataSlice[1])
	if err != nil {
		return err
	}
	if duration <= spentenergy.MinDuration || duration >= spentenergy.MaxDuration {
		return spentenergy.ErrDuration
	}
	ds.Steps = stepCount
	ds.Duration = duration
	return nil
}

// Формирует и возвращает строку с данными о прогулках и ошибку.
func (ds DaySteps) ActionInfo() (string, error) {
	distance := spentenergy.Distance(ds.Steps, ds.Height)
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps,
		ds.Weight,
		ds.Height,
		ds.Duration)
	if err != nil {
		log.Println(err)
		return "", err
	}
	res := fmt.Sprintf("Количество шагов: %d.\n", ds.Steps)
	res += fmt.Sprintf("Дистанция составила %.2f км.\n", distance)
	res += fmt.Sprintf("Вы сожгли %.2f ккал.\n", calories)
	return res, nil
}
