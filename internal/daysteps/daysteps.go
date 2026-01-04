package daysteps

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/spentcalories"
)

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

func parsePackage(data string) (int, time.Duration, error) {
	// TODO: реализовать функцию
	splitString := strings.Split(data, ",") // разделяем строку надвое
	if len(splitString) != 2 {
		return 0, 0, errors.New("число входящих данных функции parsePackage не равно 2")
	}

	steps, err := strconv.Atoi(splitString[0]) // получаем число шагов, ошибку, int, error
	if err != nil {
		return 0, 0, err // возврат ошибки преобразования строки в число шагов
	}
	if steps <= 0 {
		return 0, 0, errors.New("неположительное число шагов")
	}

	duration, err := time.ParseDuration(splitString[1]) // получаем длительность, time.Duration
	if err != nil {
		return 0, 0, err // возврат ошибки преобразования строки в интервал
	}

	if duration <= 0 {
		return 0, 0, errors.New("неположительная длительность")
	}

	return steps, duration, nil // возврат без ошибок, int, time.Duration, error
}

func DayActionInfo(data string, weight, height float64) string {
	// TODO: реализовать функцию
	steps, duration, err := parsePackage(data) // получаем число шагов, длительность, ошибку, int, time.Duration, error
	if err != nil {
		log.Println(err) // вывод в лог ошибки, возвращённой из функции parsePackage
		return ""        // и возврат пустой строки
	}

	if steps <= 0 {
		log.Println(errors.New("неположительное число шагов")) // вывод в лог ошибки
		return ""                                              // возврат пустой строки при неположительном числе шагов
	}

	if duration <= 0 {
		log.Println(errors.New("неположительная длительность")) // вывод в лог ошибки
		return ""                                               // и возврат пустой строки
	}

	way := float64(steps) * stepLength // дистанция в метрах, float64
	way /= mInKm                       // дистанция в километрах, float64

	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration) // количество потраченных калорий, float64
	if err != nil {
		log.Println(err) // вывод в лог ошибки, возвращённой из функции spentcalories.WalkingSpentCalories
		return ""        // и возврат пустой строки
	}

	output := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", steps, way, calories)
	return output
}
