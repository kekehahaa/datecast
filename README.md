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
Агенту нужен доступ к обеим VM, Git, Bash, SSH и Python 3. Первый запуск выполните
кнопкой Build Now. Затем Jenkins проверяет изменения в main каждые пять минут.
Разрешайте изменения в этой ветке только доверенным пользователям.

1. **Checkout** получает код из GitHub. При сбое этой операции допускается до трёх попыток.
2. **Lint and tests** запускает golangci-lint и `go test -count=1 -v ./...`.
   Ненулевой код завершения останавливает запуск последующих стадий.
3. **Build** собирает образ из исходников этого же коммита на datecast-build.
4. **Deploy** загружает готовый образ и конфигурацию мониторинга на master1-sop-a63a.
   Jenkins передаёт файл окружения через SSH только на эту VM. Compose ждёт
   готовности всех сервисов с помощью `up --no-build -d --wait`.
5. **Smoke** проверяет API, документацию, метрики, Grafana и значение
   `up{job="datecast"}` в Prometheus. Для повторной проверки выполните
   `python3 ci/smoke.py 192.168.56.10`.

## Повторный запуск и локальная разработка

После выключения VM достаточно `vagrant up`. Для остановки используйте
`vagrant halt`. При пересоздании машин обновите `datecast-hosts`. Удаление VM
уничтожит локальные тома БД. Изменение паролей в файле не меняет пароли
уже инициализированных PostgreSQL и Grafana.

На машине с Docker без Jenkins можно запустить весь стек локально. Если файл
`datecast/.env` уже существует, пропустите генерацию и проверьте наличие всех
переменных из шаблона. Для API нужен свободный порт 8080.

```bash
python3 ci/generate-env.py datecast/.env
cd datecast
docker compose up -d --build --wait
python3 ../ci/smoke.py 127.0.0.1
```

Тесты можно запускать отдельно в каталоге `datecast` с Go 1.25 или новее.
Для обновления документации нужен swag.

```bash
go vet ./...
go test ./...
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
| А4 | [Спецификация](datecast/cmd/datecast/docs/swagger.yaml) и [тест покрытия маршрутов](datecast/cmd/datecast/routes_test.go) проверяют шесть методов API. |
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
vagrant ssh master1-sop-a63a -c 'hostname && sudo docker compose --project-directory /home/datecast/datecast ps'
python3 ci/smoke.py 192.168.56.10
```
