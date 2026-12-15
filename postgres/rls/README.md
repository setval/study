# PostgreSQL Row-Level Security (RLS) — Примеры

Набор практических SQL-примеров по **Row-Level Security (RLS)** в PostgreSQL: от базовых политик по ролям БД до multi-tenant изоляции и частых подводных камней.

## Быстрый запуск

1. Поднимите PostgreSQL в Docker из этой директории:

```bash
docker compose up -d
```

2. Запустите любой пример через `psql` внутри контейнера:

```bash
docker exec -it pg-rls-study psql -U admin -d rls_study -f /examples/01_basic_by_db_user.sql
docker exec -it pg-rls-study psql -U admin -d rls_study -f /examples/02_multi_tenant_app_context.sql
docker exec -it pg-rls-study psql -U admin -d rls_study -f /examples/03_permissive_vs_restrictive.sql
docker exec -it pg-rls-study psql -U admin -d rls_study -f /examples/04_pitfalls_and_tips.sql
```

3. Остановить и удалить контейнер:

```bash
docker compose down
```

## Что внутри

| Файл | Тема |
| :--- | :--- |
| [01_basic_by_db_user.sql](./01_basic_by_db_user.sql) | Базовый RLS по ролям БД (`current_user`), раздельные политики для `SELECT`, `INSERT` (`WITH CHECK`), `UPDATE` (`USING` + `WITH CHECK`), `DELETE`. |
| [02_multi_tenant_app_context.sql](./02_multi_tenant_app_context.sql) | Реальный паттерн для бэкенда с пулом соединений: одна роль `app_user` + контекст через `SET LOCAL app.tenant_id` и `current_setting(..., true)`. |
| [03_permissive_vs_restrictive.sql](./03_permissive_vs_restrictive.sql) | Комбинирование политик: `AS PERMISSIVE` (`OR`) и `AS RESTRICTIVE` (`AND`). |
| [04_pitfalls_and_tips.sql](./04_pitfalls_and_tips.sql) | Подводные камни: `FORCE ROW LEVEL SECURITY` для владельца таблицы, `security_invoker = true` для `VIEW` (PG 15+), просмотр `pg_policies` и `EXPLAIN`. |

## Шпаргалка по RLS

- **Включить RLS на таблице:** `ALTER TABLE tbl ENABLE ROW LEVEL SECURITY;`
  *(Если политик нет, по умолчанию доступ к строкам запрещён для всех, кроме владельца таблицы и ролей с `SUPERUSER` / `BYPASSRLS`.)*
- **Заставить владельца таблицы тоже подчиняться RLS:** `ALTER TABLE tbl FORCE ROW LEVEL SECURITY;`
- **`USING` vs `WITH CHECK`:**
  - `USING` — фильтр видимости существующих строк (`SELECT`, `UPDATE`, `DELETE`).
  - `WITH CHECK` — проверка новых или изменённых строк (`INSERT`, `UPDATE`).
- **Производительность:** обязательно создавайте индексы на колонки, участвующие в условиях RLS (например, `tenant_id`, `owner_id`).
