package actioninfo

import (
	"fmt"
	"log"
)

type DataParser interface {
	// TODO: добавить методы
	Parse(string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	// TODO: реализовать функцию
	for _, s := range dataset {
		err := dp.Parse(s)
		if err != nil {
			log.Println("a problem occur while parsing")
		}

		msg, err2 := dp.ActionInfo()
		if err2 != nil {
			log.Println("a problem occur while render information")
		} else {
			fmt.Println(msg)
		}
	}
}
