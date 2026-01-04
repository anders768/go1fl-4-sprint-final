package spentcalories

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	// lenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

func parseTraining(data string) (int, string, time.Duration, error) {
	// TODO: реализовать функцию
	splitString := strings.Split(data, ",") // разделяем строку натрое
	if len(splitString) != 3 {
		return 0, "", 0, errors.New("число входящих данных функции parsePackage не равно 3")
	}

	steps, err := strconv.Atoi(splitString[0]) // получаем число шагов, int, error
	if err != nil {
		return 0, "", 0, err // ошибка преобразования строки в число шагов
	}
	if steps <= 0 {
		return 0, "", 0, errors.New("неположительное число шагов")
	}

	activity := splitString[1] // вторую часть не преобразовываем, т.к. она изначально нужного типа, string

	duration, err := time.ParseDuration(splitString[2]) // получаем длительность, time.Duration, error
	if err != nil {
		return 0, "", 0, err // ошибка преобразования строки в интервал
	}

	if duration <= 0 {
		return 0, "", 0, errors.New("неположительная длительность")
	}

	return steps, activity, duration, nil // возврат без ошибок, int, string, time.Duration, error
}

func distance(steps int, height float64) float64 {
	// TODO: реализовать функцию
	stepLength := height * stepLengthCoefficient // длина шага в метрах, float64
	return float64(steps) * stepLength / mInKm   // возврат дистанции в километрах, float64
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию
	if duration <= 0 {
		return 0 // возвращаем ноль, если длительность не больше ноля
	}

	way := distance(steps, height) // дистанция в километрах, float64
	durHours := duration.Hours()   // длительность в часах, float64
	return way / durHours          // возвращаем среднюю скорость в километрах в час, float64
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	// TODO: реализовать функцию
	steps, activity, duration, err := parseTraining(data) // получаем число шагов, тип тренировки, длительность, int, string, time.Duration
	if err != nil {
		log.Println(err) // вывод в лог ошибки, возвращённой из функции parseTraining
		return "", err
	}

	switch activity {
	case "бег", "Бег": // строка по бегу
		durHours := duration.Hours()                                         // длительность в часах, float64
		way := distance(steps, height)                                       // дистанция в километрах, float64
		mSpeed := meanSpeed(steps, height, duration)                         // скорость (средняя) в километрах в час, float64
		calories, _ := RunningSpentCalories(steps, weight, height, duration) // количество потраченных калорий, float64; обрабатывать ли ошибку?
		output := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", activity, durHours, way, mSpeed, calories)
		return output, nil
	case "ходьба", "Ходьба": // строка по ходьбе
		durHours := duration.Hours()                                         // длительность в часах, float64
		way := distance(steps, height)                                       // дистанция в километрах, float64
		mSpeed := meanSpeed(steps, height, duration)                         // скорость (средняя) в километрах в час, float64
		calories, _ := WalkingSpentCalories(steps, weight, height, duration) // количество потраченных калорий, float64; обрабатывать ли ошибку?
		output := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", activity, durHours, way, mSpeed, calories)
		return output, nil
	default:
		return "", errors.New("неизвестный тип тренировки")
	}
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0, errors.New("неположительное число шагов")
	}
	if weight <= 0 {
		return 0, errors.New("неположительный вес")
	}
	if height <= 0 {
		return 0, errors.New("неположительный рост")
	}
	if duration <= 0 {
		return 0, errors.New("неположительный интервал")
	}

	mSpeed := meanSpeed(steps, height, duration)      // скорость (средняя) в километрах в час, float64
	durMinutes := duration.Minutes()                  // длительность в минутах, float64
	calories := weight * mSpeed * durMinutes / minInH // количество потраченных калорий, float64
	return calories, nil                              // возвращаем их и ошибку
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0, errors.New("неположительное число шагов")
	}
	if weight <= 0 {
		return 0, errors.New("неположительный вес")
	}
	if height <= 0 {
		return 0, errors.New("неположительный рост")
	}
	if duration <= 0 {
		return 0, errors.New("неположительный интервал")
	}

	mSpeed := meanSpeed(steps, height, duration)                                   // скорость (средняя) в километрах в час, float64
	durMinutes := duration.Minutes()                                               // длительность в минутах, float64
	calories := weight * mSpeed * durMinutes / minInH * walkingCaloriesCoefficient // количество потраченных калорий, float64
	return calories, nil                                                           // возвращаем их и ошибку
}
