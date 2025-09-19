package actioninfo

import (
	"log"
)

type DataParser interface {
	Parse(string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	if len(dataset) == 0 {
		log.Print("недостаточно данных")
		return
	}
	for _, i := range dataset {
		err := dp.Parse(i)
		if err != nil {
			log.Print(err)
		}
	}
	dp.ActionInfo()
}
