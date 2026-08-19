package api

import (
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const DateFormat = "20060102"

func afterNow(date, now time.Time) bool {

	dateOnly := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, date.Location())
	nowOnly := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	return dateOnly.After(nowOnly)
}

// Достаём из поля repeat букву и слайс строк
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

	case "w":

		var repeatInt []int
		for i := 1; i < len(repeatStr); i++ {
			part := repeatStr[i]
			num, err := strconv.Atoi(part)
			if err != nil {
				return "", nil, fmt.Errorf("некорректное значение '%s': должно быть числом", part)
			}
			if num < 1 || num > 7 {
				return "", nil, fmt.Errorf("недопустимое значение дня недели %d (должно быть 1-7)", num)
			}
			repeatInt = append(repeatInt, num)
		}

		if len(repeatInt) == 0 {
			return "", nil, fmt.Errorf("не указаны дни недели")
		}
		return "w", repeatInt, nil

	case "m":

		spaceIdx := strings.Index(s, " ")
		if spaceIdx == -1 {
			return "", nil, fmt.Errorf("не указаны дни месяца")
		}

		daysStr := s[spaceIdx+1:]

		// Проверяем, есть ли второй пробел (разделитель дней и месяцев)
		secondSpaceIdx := strings.Index(daysStr, " ")

		var days, months []int

		if secondSpaceIdx == -1 {
			// Только дни, без месяцев
			dayRe := regexp.MustCompile("[ ,]")
			dayParts := dayRe.Split(daysStr, -1)
			for _, dp := range dayParts {
				if dp == "" {
					continue
				}
				num, err := strconv.Atoi(dp)
				if err != nil {
					return "", nil, fmt.Errorf("некорректный день '%s'", dp)
				}
				if num < -31 || num > 31 || num == 0 {
					return "", nil, fmt.Errorf("недопустимый день месяца %d", num)
				}
				days = append(days, num)
			}
		} else {
			// Есть и дни, и месяцы
			daysPart := daysStr[:secondSpaceIdx]
			monthsPart := daysStr[secondSpaceIdx+1:]

			dayRe := regexp.MustCompile("[ ,]")
			dayParts := dayRe.Split(daysPart, -1)
			for _, dp := range dayParts {
				if dp == "" {
					continue
				}
				num, err := strconv.Atoi(dp)
				if err != nil {
					return "", nil, fmt.Errorf("некорректный день '%s'", dp)
				}
				if num < -31 || num > 31 || num == 0 {
					return "", nil, fmt.Errorf("недопустимый день месяца %d", num)
				}
				days = append(days, num)
			}

			monthRe := regexp.MustCompile("[ ,]")
			monthParts := monthRe.Split(monthsPart, -1)
			for _, mp := range monthParts {
				if mp == "" {
					continue
				}
				num, err := strconv.Atoi(mp)
				if err != nil {
					return "", nil, fmt.Errorf("некорректный месяц '%s'", mp)
				}
				if num < 1 || num > 12 {
					return "", nil, fmt.Errorf("недопустимый месяц %d", num)
				}
				months = append(months, num)
			}
		}

		if len(days) == 0 {
			return "", nil, fmt.Errorf("не указаны дни месяца")
		}

		repeatInt := append(days, -999)
		repeatInt = append(repeatInt, months...)

		return "m", repeatInt, nil

	default:
		return "", nil, fmt.Errorf("Вернулся некорректный период: %s", command)
	}
}

// Проверяем поле repeat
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

	case "w":
		// Создаём массив допустимых дней
		allowedDays := make([]bool, 8) // индексы 1-7
		for _, day := range repeatInt {
			allowedDays[day] = true
		}

		for {
			date = date.AddDate(0, 0, 1)
			goWeekday := date.Weekday()
			taskWeekday := weekdayFromGo(goWeekday)

			if allowedDays[taskWeekday] && afterNow(date, now) {
				return date.Format(DateFormat), nil
			}
		}

	case "m":

		splitIdx := -1
		for i, num := range repeatInt {
			if num == -999 {
				splitIdx = i
				break
			}
		}

		var days, months []int
		if splitIdx >= 0 {
			days = repeatInt[:splitIdx]
			months = repeatInt[splitIdx+1:]
		} else {
			days = repeatInt
		}

		// Создаём карту допустимых дней
		allowedDays := make(map[int]bool)
		for _, day := range days {
			allowedDays[day] = true
		}

		// Создаём карту допустимых месяцев
		allowedMonths := make(map[int]bool)
		if len(months) > 0 {
			for _, month := range months {
				allowedMonths[month] = true
			}
		} else {
			// Если месяцы не указаны, разрешены все
			for m := 1; m <= 12; m++ {
				allowedMonths[m] = true
			}
		}

		// Ищем ближайшую подходящую дату
		start := date

		for date.Before(start.AddDate(10, 0, 0)) {
			date = date.AddDate(0, 0, 1)

			day := date.Day()
			month := int(date.Month())
			year := date.Year()

			if !allowedMonths[month] {
				continue
			}

			dayMatch := false

			for _, allowedDay := range days {
				if allowedDay > 0 && allowedDay == day {
					dayMatch = true
					break
				}

				if allowedDay < 0 {
					lastDay := time.Date(
						year,
						time.Month(month)+1,
						0,
						0, 0, 0, 0,
						date.Location(),
					).Day()

					actualDay := lastDay + allowedDay + 1
					if actualDay == day {
						dayMatch = true
						break
					}
				}
			}

			if dayMatch && afterNow(date, now) {
				return date.Format(DateFormat), nil
			}
		}

		return "", fmt.Errorf("для указанного правила не существует подходящей даты")

	default:
		return "", fmt.Errorf("Неподдерживаемый формат")
	}
}

func weekdayFromGo(w time.Weekday) int {
	if w == 0 {
		return 7
	}
	return int(w)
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
