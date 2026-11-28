package events

import "github.com/google/uuid"

const titleValidationErrMsg string = "ошибка при проверке заголовка"
const dateErrMsg string = "неверный формат даты"
const eventValidationErrMsg string = "event is invalid"


func getNewId() string {
	return uuid.New().String()
}