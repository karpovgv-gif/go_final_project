package api

import (
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"time"
)

const DateFormat = "20060102"

func afterNow(date, now time.Time) bool {

	dateOnly := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, date.Location())
	nowOnly := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	return dateOnly.After(nowOnly)
}

func repeatConvert(s string) (string, []int, error) {
	if s == "" {
		return "", nil, fmt.Errorf("В правиле повторения пустая строка")
	}
	re := regexp.MustCompile("[ ,]")
	repeatStr := re.Split(s, -1)
	if len(repeatStr) == 0 {
		return "", nil, fmt.Errorf("Пустой результат разбиения %s", s)
	}

	command := repeatStr[0]

	switch command {
	case "d":
		var repeatInt []int
		for i := 1; i < len(repeatStr); i++ {
			part := repeatStr[i]
			num, err := strconv.Atoi(part)
			if err != nil {
				// Если нашли не число там, где ждали числа — это ошибка всей операции
				return "", nil, fmt.Errorf("некорректное значение '%s': должно быть числом", part)
			}

			if num <= 0 || num > 400 {
				return "", nil, fmt.Errorf("значение дней выходит за допустимые пределы (1–400)")
			}

			repeatInt = append(repeatInt, num)
		}
		return "d", repeatInt, nil

	case "y":
		var repeatInt []int
		if len(repeatStr) > 1 {

			return "", nil, fmt.Errorf("некорректное значение '%s': должно быть ", "y")

		} else {
			repeatInt = append(repeatInt, 1)
		}
		return "y", repeatInt, nil

	default:
		return "", nil, fmt.Errorf("Вернулся некорректный период: %s", command)
	}
}

func checkRepeat(repeat string) error {
	if repeat == "" {
		return nil
	}

	re := regexp.MustCompile("[ ,]")
	repeatStr := re.Split(repeat, -1)
	if len(repeatStr) == 0 {
		return fmt.Errorf("Пустой результат разбиения %s", repeat)
	}

	command := repeatStr[0]

	switch command {
	case "d":
		for i := 1; i < len(repeatStr); i++ {
			part := repeatStr[i]
			num, err := strconv.Atoi(part)
			if err != nil {
				return fmt.Errorf("некорректное значение '%s': должно быть числом", part)
			}

			if num <= 0 || num > 400 {
				return fmt.Errorf("значение дней выходит за допустимые пределы (1–400)")
			}
		}
		return nil

	case "y":
		if len(repeatStr) > 1 {
			return fmt.Errorf("некорректное значение для 'y'")
		}
		return nil

	default:
		return fmt.Errorf("Неподдерживаемый формат повторения: %s", command)
	}
}

func NextDate(now time.Time, dstart string, repeat string) (string, error) {

	date, err := time.Parse(DateFormat, dstart)
	if err != nil {
		return "", err
	}

	var period string

	// Получаем условие для повторения
	period, repeatInt, err := repeatConvert(repeat)
	if err != nil {
		return "", err
	} else if len(repeatInt) == 0 {
		return "", fmt.Errorf("Не указано значение интервала")
	}

	switch period {
	case "d":
		for {
			date = date.AddDate(0, 0, repeatInt[0])
			if afterNow(date, now) {
				break
			}
		}
		dateStr := date.Format(DateFormat)
		return dateStr, err

	case "y":
		for {
			date = date.AddDate(repeatInt[0], 0, 0)
			if afterNow(date, now) {
				break
			}
		}
		dateStr := date.Format(DateFormat)
		return dateStr, err

	default:
		return "", fmt.Errorf("Неподдерживаемый формат")
	}
}

// Создаём обработчик для "/api/nextdate"
func nextDateHandler(w http.ResponseWriter, r *http.Request) {

	nowParam := r.FormValue("now")
	dateParam := r.FormValue("date")
	repeatParam := r.FormValue("repeat")

	if dateParam == "" {
		http.Error(w, "Параметр 'date' обязателен", http.StatusBadRequest)
		return
	}
	if repeatParam == "" {
		http.Error(w, "Параметр 'repeat' обязателен", http.StatusBadRequest)
		return
	}

	var now time.Time
	if nowParam == "" {
		now = time.Now()
	} else {
		parsed, err := time.Parse(DateFormat, nowParam)
		if err != nil {
			http.Error(w, fmt.Sprintf("Неверный формат параметра 'now': %v", err), http.StatusBadRequest)
			return
		}
		now = parsed
	}

	resultDate, err := NextDate(now, dateParam, repeatParam)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	fmt.Fprint(w, resultDate)
}
