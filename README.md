Это планировщик задач.

Кроме базового функционала тут реализован интервал планирования на месяц и неделю (nextdate.go  "m" "w").

Запускается локально в браузере по адресу http://localhost:7540/

Создал Dockerfile. Для старта запустил Docker.desktop и выполнил команду docker run --rm -p 7540:7540 my-app:v1 После этого в браузере http://localhost:7540/

Параметры в tests/settings.go не менял
var Port = 7540
var DBFile = "../scheduler.db"
var FullNextDate = false
var Search = false
var Token = ``