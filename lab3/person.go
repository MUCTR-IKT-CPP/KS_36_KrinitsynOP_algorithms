// person.go — структура «человек» для тестов
package main

import (
	"fmt"
	"time"
)

// Person хранит фамилию, имя, отчество и дату рождения.
type Person struct {
	LastName   string
	FirstName  string
	MiddleName string
	BirthDate  time.Time
}

// String — красивый вывод для печати.
func (p Person) String() string {
	return fmt.Sprintf("%s %s %s (%s)",
		p.LastName, p.FirstName, p.MiddleName,
		p.BirthDate.Format("02.01.2006"))
}

// Age считает возраст человека на указанную дату.
func (p Person) Age(now time.Time) int {
	years := now.Year() - p.BirthDate.Year()
	// если день рождения ещё не наступил в этом году — вычитаем 1
	if now.YearDay() < p.BirthDate.YearDay() {
		years--
	}
	return years
}