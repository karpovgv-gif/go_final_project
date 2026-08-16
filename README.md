Это планировщик задач.

Кроме базового функционала тут реализован интервал планирования на месяц и неделю (nextdate.go  "m" "w").

Никаких дополнительных флагов не реализовано, запускается локально в браузере по адресу http://localhost:7540/

Параметры в tests/settings.go не менял
var Port = 7540
var DBFile = "../scheduler.db"
var FullNextDate = false
var Search = false
var Token = ``