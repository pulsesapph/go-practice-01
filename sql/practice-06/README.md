# Практическая работа №6: PostgreSQL и SQL

Продолжение системы задач из ПР №5: таблица `tasks` содержит ID, название, статус и приоритет; добавлены проект и время создания. Go-код предыдущих практик не изменяется. Подключение Go к БД будет в ПР №7.

## Локальная база

Используется отдельная учебная база `tasks_lab`, PostgreSQL 17+, роль `student`, адрес `127.0.0.1`, порт `55432`. Программа и данные находятся вне Git, в `%LOCALAPPDATA%\GoPractice\PostgreSQL17`. Пароль хранится локально в `pgpass.conf`, а не в SQL или репозитории. Служба Windows и автозагрузка не создаются.

Из корня личного `go-practice-01`:

```powershell
.\sql\practice-06\start-db.ps1
.\sql\practice-06\connect.ps1
```

В интерактивном psql: `\dt` — таблицы, `\d projects` и `\d tasks` — структура, `\q` — выход. В PowerShell вместо отсутствующей в PATH команды `psql` используется `connect.ps1`; ему можно передать обычные аргументы psql.

## Основной сценарий

`01_schema.sql` выполняется только один раз в пустой `tasks_lab`:

```powershell
.\sql\practice-06\connect.ps1 -f sql/practice-06/01_schema.sql
```

Если таблицы уже созданы при подготовке решения, начинайте с `02_seed.sql`. Он очищает только учебные таблицы и сбрасывает счётчики. Не запускайте его в базе с нужными данными.

```powershell
.\sql\practice-06\connect.ps1 -f sql/practice-06/02_seed.sql
.\sql\practice-06\connect.ps1 -f sql/practice-06/03_select.sql
.\sql\practice-06\connect.ps1 -f sql/practice-06/04_mutations.sql
.\sql\practice-06\connect.ps1 -f sql/practice-06/05_verify.sql
.\sql\practice-06\connect.ps1 -f sql/practice-06/06_assert_constraints.sql
```

После seed: 2 проекта, 4 задачи. Фильтр новых задач с приоритетом >=2 возвращает «Написать API» (3), затем «Изучить Go» (2). JOIN показывает название проекта каждой задачи. После mutations остаются 2 проекта и 4 задачи; «Изучить Go» завершена, приоритет «Написать API» равен 2, добавлена «Протестировать API», удалена «Временная задача».

`05_verify.sql` должен вывести `NOTICE: OK: 2 проекта, 4 задачи, JOIN, INSERT, UPDATE, DELETE`. `06_assert_constraints.sql` — пять сообщений PASS и `NOTICE: OK: 5 ограничений действуют, данные остались неизменными`. Проверяются не только количества, но и неизменность содержимого строк после ожидаемых ошибок. Значения последовательностей при ошибочных INSERT могут увеличиваться: пропуски ID допустимы.

## Пять ожидаемых ошибок

Выполняйте каждый файл отдельно после основного сценария. Ненулевой код завершения psql здесь ожидается:

```powershell
.\sql\practice-06\connect.ps1 -f sql/practice-06/negative/01_foreign_key.sql
.\sql\practice-06\connect.ps1 -f sql/practice-06/negative/02_priority.sql
.\sql\practice-06\connect.ps1 -f sql/practice-06/negative/03_empty_name.sql
.\sql\practice-06\connect.ps1 -f sql/practice-06/negative/04_restrict.sql
.\sql\practice-06\connect.ps1 -f sql/practice-06/negative/05_unique.sql
```

| Файл | Причина | SQLSTATE |
| --- | --- | --- |
| 01_foreign_key | Нет проекта 999999, FOREIGN KEY запрещает ссылку | 23503 |
| 02_priority | Приоритет 9 нарушает CHECK 1–3 | 23514 |
| 03_empty_name | Имя из пробелов нарушает CHECK | 23514 |
| 04_restrict | У проекта есть задачи, ON DELETE RESTRICT запрещает удаление | 23503 |
| 05_unique | Такое имя проекта уже есть, UNIQUE запрещает повтор | 23505 |

После ошибок снова выполните `05_verify.sql` — строки должны остаться на месте. Не объединяйте эти пять файлов в общую транзакцию с ожидаемыми ошибками.

## Самостоятельная и дополнительная части

```powershell
.\sql\practice-06\connect.ps1 -f sql/practice-06/07_independent.sql
.\sql\practice-06\connect.ps1 -f sql/practice-06/08_update_by_id.sql
.\sql\practice-06\connect.ps1 -f sql/practice-06/09_rollback.sql
```

`07_independent.sql` выбирает незавершённые задачи проекта «Учебный бэкенд», сортирует по приоритету DESC, затем по ID ASC. Добавляет третий проект «Аналитика» без задач и показывает его с количеством 0 через LEFT JOIN; встроенная проверка подтверждает результат.

`08_update_by_id.sql` демонстрирует UPDATE конкретного ID=2 и откат изменения. ID — уникальный первичный ключ; заголовки задач не уникальны и могут изменяться. `09_rollback.sql` сохраняет исходное количество во временной таблице, выполняет BEGIN → INSERT → ROLLBACK и проверяет, что количество задач не изменилось.

Для возврата к базовым двум проектам выполните `02_seed.sql`, затем `03_select.sql`, `04_mutations.sql`, `05_verify.sql`, `06_assert_constraints.sql`. Повторный запуск `01_schema.sql` не требуется.

## Кратко для защиты

- Связь 1:N: один `projects.id` может быть указан в нескольких строках `tasks.project_id`; каждая задача обязана иметь существующий проект.
- PRIMARY KEY — уникальная идентификация; FOREIGN KEY — связь; NOT NULL — запрет NULL; UNIQUE — уникальность имён; CHECK — допустимые значения.
- JOIN показывает совпавшие пары. LEFT JOIN сохраняет также проекты без задач. `COUNT(t.id)` не считает NULL у отсутствующей задачи, поэтому даёт 0; `COUNT(*)` посчитал бы строку проекта и дал 1.
- Без ORDER BY порядок строк не гарантирован.
- BEGIN начинает транзакцию, COMMIT сохраняет, ROLLBACK отменяет. RESTRICT не удаляет проект с задачами; CASCADE удалил бы связанные задачи.
- В отличие от JSON ПР №5, PostgreSQL проверяет связи и ограничения на стороне сервера и поддерживает транзакции и одновременную работу клиентов. В JSON эти правила и согласование изменений нужно реализовывать приложению.

Остановка сервера с сохранением данных:

```powershell
.\sql\practice-06\stop-db.ps1
```

Примечание по каркасу курса: на PostgreSQL 17.12 блокировка DELETE через внешний ключ с ON DELETE RESTRICT возвращает foreign_key_violation (23503), а не restrict_violation (23001). Обработчик в 06_assert_constraints.sql и ожидаемый SQLSTATE исправлены по фактическому выполнению.
