// Реализует вывод общей информации обо всех тренировках и прогулках.
package actioninfo

import (
	"fmt"
	"log"
)

// Интерфейс для работы с прогулками и тренировками.
type DataParser interface {
	Parse(datastring string) (err error)
	ActionInfo() (string, error)
}

// Вывод информации о прогулках и тренировках.
func Info(dataset []string, dp DataParser) {
	for _, val := range dataset {
		err := dp.Parse(val)
		if err != nil {
			log.Println(err)
			continue
		}
		info, err := dp.ActionInfo()
		if err != nil {
			log.Println(err)
			continue
		}
		fmt.Print(info)
	}
}
