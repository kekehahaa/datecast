
# Datecast

Учебный проект CI/CD для Go API с PostgreSQL и Redis. Jenkins на Mac читает
[репозиторий GitHub](https://github.com/kekehahaa/datecast) и запускает команды по SSH.
На Ubuntu с адресом `192.168.56.11` выполняются линтер, тесты и сборка Docker.
На Ubuntu с адресом `192.168.56.10` запускаются пять контейнеров.
Для переноса образа используется `docker save | docker load`. Тег совпадает с SHA коммита.

## Демонстрация

| Компонент | Адрес |
| --- | --- |
| Jenkins | [Задача datecast](http://localhost:8080/job/datecast/) |
| API | [Готовность БД и Redis](http://192.168.56.10:8080/health) |
| Swagger UI | [Интерфейс](http://192.168.56.10:8080/swagger/index.html) и [OpenAPI 2.0](http://192.168.56.10:8080/swagger/doc.json) |
| Prometheus | [Targets](http://192.168.56.10:9090/targets) и [метрики API](http://192.168.56.10:8080/metrics) |
| Grafana | [Дашборд Datecast](http://192.168.56.10:3000/d/datecast) |

Grafana использует логин `admin`. Начальный пароль задаёт `GRAFANA_ADMIN_PASSWORD`
из файла окружения деплоя. Сами пароли в Git не входят. Порты PostgreSQL и Redis
доступны только внутри сети Compose. Стенд рассчитан на закрытую сеть VirtualBox.

## Прогноз погоды и прогулки

После входа через `POST /user/login` скопируйте `access_token`. В Swagger нажмите
**Authorize** и введите `Bearer <access_token>`. Таблицы `user` и `refreshToken`
для регистрации и входа создаёт [001_init.sql](datecast/migrations/001_init.sql) до запуска API.

| Метод и путь | Параметры запроса | Результат |
|---|---|---|
| `GET /auth/weather/forecast` | `city`, `date`, `time` | Температура и ощущаемая температура в °C, ветер в м/с, влажность и вероятность осадков в процентах, код и описание погоды |
| `GET /auth/weather/recommendation` | `city`, `date`, `time` | Оценка от 0 до 100, рекомендация и причины снижения оценки |
| `GET /auth/weather/best-time` | `city`, `date`, `duration` | Начало, конец и средняя оценка лучшего интервала из 1–24 полных часов |
| `GET /auth/weather/outfit` | `city`, `date`, `time` | Одежда, аксессуары, необходимость зонта и предупреждение при опасных условиях |

Пример для локального запуска. Сохраните токен в переменную `TOKEN`.

```bash
base=http://127.0.0.1:8080/auth/weather
day=$(python3 -c 'from datetime import datetime, timedelta; from zoneinfo import ZoneInfo; print(datetime.now(ZoneInfo("Europe/Moscow")).date() + timedelta(days=1))')
for route in forecast recommendation outfit; do
  curl -sS -H "Authorization: Bearer $TOKEN" "$base/$route?city=Moscow&date=$day&time=15:30"
done
curl -sS -H "Authorization: Bearer $TOKEN" "$base/best-time?city=Moscow&date=$day&duration=2"
```

Сервис выбирает первое совпадение в [поиске городов Open-Meteo](https://open-meteo.com/en/docs/geocoding-api).
Проверьте поля `city` и `timezone` в ответе. Дата в формате `YYYY-MM-DD`
доступна с сегодняшнего дня по 15-й день включительно по местному времени города.
Прогноз почасовой, поэтому для `15:30` сервис вернёт данные на `15:00`.
Можно запросить текущий час. Для прогулки на сегодня сервис выбирает только
ещё не начавшиеся полные часы. Конец суток обозначается как `24:00`.

Оценка начинается со 100 баллов. Штрафы за ощущаемую температуру, осадки,
ветер и влажность суммируются. От 85 баллов результат `EXCELLENT`, от 65
`GOOD`, от 45 `ACCEPTABLE`, от 25 `BAD`, ниже 25 `VERY_BAD`.
Гроза, ледяной дождь и ледяная морось дают 0 баллов. Алгоритм скользящего
окна пропускает такие часы и пропуски в данных. Из интервалов с одинаковой
средней оценкой он выбирает самый ранний.

Неверные параметры возвращают HTTP 400, отсутствие токена — 401, неизвестный
город — 404, отсутствие нужного часа или интервала — 422. Ошибки источника
возвращают 502, таймаут — 504.

Источник прогноза и кодов погоды — [Open-Meteo](https://open-meteo.com/en/docs).
Для запросов нужны исходящие HTTPS-соединения с `geocoding-api.open-meteo.com`
и `api.open-meteo.com`. Redis хранит результаты поиска города 24 часа,
прогноз на выбранный день 15 минут. Счётчики Prometheus
`datecast_openmeteo_requests_total` и `datecast_weather_cache_hits_total`
показывают число внешних запросов и попаданий в кеш соответственно.

## Подготовка с нуля

Нужны VirtualBox, Vagrant с образом bento/ubuntu-24.04, Ansible, Python 3, Git,
OpenSSH и Jenkins с плагинами Pipeline, Git, Credentials Binding и Plain Credentials.
Команды выполняются из корня репозитория.

```bash
mkdir -p .vagrant
ssh-keygen -q -t ed25519 -N '' -C datecast-jenkins -f .vagrant/datecast_ci
python3 ci/generate-env.py .vagrant/.env
vagrant up --provider=virtualbox
cat .vagrant/*.known_hosts > .vagrant/known_hosts
```

Ansible устанавливает Docker и Compose и передаёт публичный ключ учётной записи
`datecast` на обеих VM. Доступ к Docker даёт полный контроль над учебными VM.
Скрипт генерации заполняет пустые значения из `datecast/.env.example` и отказывается
перезаписывать существующий файл. Храните локальные копии ключей и паролей приватно.

В Jenkins создайте три записи типа **Secret file** в Credentials.

| ID | Файл |
| --- | --- |
| datecast-ssh | `.vagrant/datecast_ci` |
| datecast-hosts | `.vagrant/known_hosts` |
| datecast-env | `.vagrant/.env` |

Для задачи `datecast` выберите Pipeline script from SCM, Git,
`https://github.com/kekehahaa/datecast.git`, ветку `*/main` и путь `Jenkinsfile`.
Агенту нужен доступ к обеим VM, Git, Bash, SSH, Python 3 и `ansible-playbook`
из ansible-core 2.16 или новее в `PATH`. Для запуска Compose нужна коллекция
`community.docker` версии 3.8.0 или новее. Проверить её можно командой
`ansible-galaxy collection list community.docker`. Первый запуск выполните
кнопкой Build Now. Затем Jenkins проверяет изменения в main каждые пять минут.
Разрешайте изменения в этой ветке только доверенным пользователям.

1. **Checkout** получает код из GitHub. При сбое этой операции допускается до трёх попыток.
2. **Lint and tests** проверяет первую строку файлов и синтаксис плейбука, запускает golangci-lint и `go test -count=1 -v ./...`.
   Ненулевой код завершения останавливает запуск последующих стадий.
3. **Build** собирает образ из исходников этого же коммита на datecast-build.
4. **Deploy** загружает готовый образ на VM `master`. Jenkins запускает
   [плейбук](ansible/playbook.yml) с тегом `deploy`. Ansible копирует Compose,
   каталог `migrations` и настройки мониторинга, проверяет и сохраняет файл
   окружения из Jenkins Credentials. Затем запускает PostgreSQL, проверяет
   наличие таблиц и запускает остальные сервисы с готовым образом.
5. **Smoke** проверяет API, документацию, метрики, Grafana и значение
   `up{job="datecast"}` в Prometheus. Для повторной проверки выполните
   `python3 ci/smoke.py 192.168.56.10`.

## Повторный запуск и локальная разработка

После выключения VM достаточно `vagrant up`. Для остановки используйте
`vagrant halt`. При пересоздании машин обновите `datecast-hosts`. Удаление VM
уничтожит локальные тома БД. Изменение паролей в файле не меняет пароли
уже инициализированных PostgreSQL и Grafana.

На машине с Docker Compose можно запустить весь стек локально. Если файл
`datecast/.env` уже существует, пропустите генерацию и проверьте наличие всех
переменных из шаблона. Для API нужен свободный порт 8080.

```bash
python3 ci/generate-env.py datecast/.env
cd datecast
docker compose up -d --build --wait
python3 ../ci/smoke.py 127.0.0.1
```

### Миграции PostgreSQL

[Compose](datecast/docker-compose.yml) подключает [001_init.sql](datecast/migrations/001_init.sql)
только для чтения в `/docker-entrypoint-initdb.d/` контейнера `database`.
При создании тома PostgreSQL выполняет SQL в одной транзакции. API ждёт готовности
PostgreSQL и Redis. Метод `/health` возвращает 503, если отсутствует нужная
таблица или столбец.

На существующем томе PostgreSQL пропускает начальные скрипты. При деплое
Ansible запускает тот же SQL, если отсутствует `user` или `refreshToken`.
Существующие пользователи и токены сохраняются. При обычном `vagrant up`
выполняется только подготовка VM. Для изменения существующих столбцов
потребуется отдельная миграция.

Если локальный том уже создан без таблиц, выполните из корня проекта
следующие команды. Удалять том не требуется.

```bash
cd datecast
docker compose up -d --wait database
docker compose exec -T database sh -ec \
  'psql -X -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB" -f /docker-entrypoint-initdb.d/001_init.sql'
docker compose up -d --build --wait
```

### Тесты и документация

Первая строка всех текстовых файлов должна быть пустой, без пробелов и табуляции.
Исключены скрипты `.sh`, `.bash` и файлы с указанием Bash в первой строке.
Из корня проекта запустите `python3 ci/check-first-line.py` для проверки.
После `gofmt` или генерации Swagger восстановить пустые строки можно командой
`python3 ci/check-first-line.py --fix`. В CI файлы только проверяются.

Все Go-тесты собраны в [datecast/tests](datecast/tests). Запускайте их из
каталога `datecast` с Go 1.25 или новее. Тесты используют подмену HTTP-клиента
Open-Meteo и выполняются без сети, PostgreSQL и Redis.
Для обновления документации нужен swag.

```bash
go vet ./...
go test -count=1 -v ./tests/...
swag init -g cmd/datecast/main.go --parseInternal -o cmd/datecast/docs
```

Обработчик статистики администратора демонстрационный. Метод refreshtoken
проверяет cookie, выпуск нового токена в нём не реализован. Браузер передаёт
cookie с флагом Secure только через HTTPS или на localhost.

## Сверка с заданием

| Пункт | Где проверить |
| --- | --- |
| А1 | Удалённый репозиторий GitHub, ветка `main`. Сравните `git rev-parse HEAD` и `git ls-remote origin HEAD`. |
| А2 | [Хранилище PostgreSQL](datecast/internal/storage/gormsql) и [Redis](datecast/internal/storage/redis). При регистрации создаются записи пользователя и токена, Redis ограничивает частоту запросов. |
| А3 | [Dockerfile](datecast/Dockerfile) и [docker-compose.yml](datecast/docker-compose.yml) описывают сборку API и весь стек. |
| А4 | [Спецификация](datecast/cmd/datecast/docs/swagger.yaml) и [тест покрытия маршрутов](datecast/tests/routes_test.go) проверяют все маршруты API. |
| А5 | [Шаблон](datecast/.env.example) не содержит паролей. Команда `git check-ignore -v datecast/.env .vagrant/.env` показывает правила исключения. |
| Б1 | В [Jenkinsfile](Jenkinsfile) настроены стадии и опрос GitHub, в Console Output видны SHA и результат сборки. |
| Б2 | Сравните вывод `hostname` на стадиях Build и Deploy. В [Vagrantfile](Vagrantfile) заданы две VM, а [скрипт](ci/pipeline.sh) переносит образ между ними. |
| Б3 | В журнале Lint and tests видны результаты линтера и каждого Go-теста. Ошибка команды возвращается Jenkins через SSH. |
| Б4 | В Jenkins Credentials находятся три записи Secret file. Показать достаточно их ID. |
| Б5 | Проверьте столбец STATUS из `docker compose ps` на Deploy и результаты [smoke-проверок](ci/smoke.py). При недоступности PostgreSQL или Redis API отвечает HTTP 503. |
| Б6 | На странице Targets статус datecast должен быть UP. В [Grafana](datecast/monitoring) проверьте шесть панелей, в том числе p95 времени ответа, коды HTTP, память и горутины. |

Для проверки с Mac после деплоя выполните команды ниже. У контейнера app должен
быть тег с SHA собранного коммита, у всех пяти контейнеров ожидается статус healthy.

```bash
vagrant status
vagrant ssh datecast-build -c 'hostname && sudo docker image ls datecast'
vagrant ssh master -c 'hostname && sudo docker compose --project-directory /home/datecast/datecast ps'
python3 ci/smoke.py 192.168.56.10
```
