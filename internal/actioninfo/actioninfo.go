package actioninfo

import (
	"fmt"
	"log"
)

type DataParser interface {
	Parse(datastaring string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	for _, v := range dataset {
		err := dp.Parse(v)
		if err != nil {
			log.Println("ошибка", err)
			continue
		}
		line, err := dp.ActionInfo()
		if err != nil {
			log.Println("ошибка", err)
			continue
		}
		fmt.Println(line)
	}
}
