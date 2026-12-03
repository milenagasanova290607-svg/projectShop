package models

import (
	"log"
	"reflect"
)

func ShowType(value interface{}) {
	valueType := reflect.TypeOf(value)

	log.Println("Тип данных:", valueType)
	if valueType == nil || valueType.Kind() != reflect.Struct {
		return
	}

	for i := 0; i < valueType.NumField(); i++ {
		field := valueType.Field(i)

		log.Println("Поле:", field.Name, "Тип:", field.Type)
	}
}
