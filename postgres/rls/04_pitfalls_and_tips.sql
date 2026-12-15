-- ============================================================================
-- Пример 4: Частые грабли (Pitfalls) и полезные приёмы
-- ============================================================================

DROP VIEW IF EXISTS v_secrets_unsafe CASCADE;
DROP VIEW IF EXISTS v_secrets_safe CASCADE;
DROP TABLE IF EXISTS secrets CASCADE;

DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'table_owner') THEN
        CREATE ROLE table_owner LOGIN PASSWORD 'owner';
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'regular_user') THEN
        CREATE ROLE regular_user LOGIN PASSWORD 'user';
    END IF;
END $$;

-- 1. Владелец таблицы (table_owner) по умолчанию ОБХОДИТ RLS!
SET ROLE table_owner;

CREATE TABLE secrets (
    id    SERIAL PRIMARY KEY,
    owner TEXT NOT NULL,
    data  TEXT NOT NULL
);

INSERT INTO secrets (owner, data) VALUES
    ('regular_user', 'Секрет обычного пользователя'),
    ('someone_else', 'Чужой секрет');

GRANT SELECT ON secrets TO regular_user;

ALTER TABLE secrets ENABLE ROW LEVEL SECURITY;

CREATE POLICY only_own_secrets ON secrets
    FOR SELECT
    USING (owner = current_user);

-- table_owner всё равно видит ВСЕ строки:
SELECT 'owner without FORCE' AS check_name, * FROM secrets;

-- Чтобы RLS применялся даже к владельцу таблицы, нужен FORCE ROW LEVEL SECURITY:
ALTER TABLE secrets FORCE ROW LEVEL SECURITY;

-- Теперь table_owner тоже подчиняется политике (увидит 0 строк, т.к. owner != 'table_owner'):
SELECT 'owner with FORCE' AS check_name, * FROM secrets;

RESET ROLE;

-- ============================================================================
-- 2. Осторожно с VIEW!
-- ============================================================================
-- По умолчанию VIEW выполняется с правами создателя VIEW (security_definer-поведение).
-- Если VIEW создал суперпользователь (admin), то обычный пользователь через VIEW
-- может увидеть ВСЕ строки, обойдя RLS!

-- Небезопасный VIEW (создан от admin):
CREATE VIEW v_secrets_unsafe AS
    SELECT id, owner, data FROM secrets;
GRANT SELECT ON v_secrets_unsafe TO regular_user;

-- Безопасный VIEW (PostgreSQL 15+): security_invoker = true
-- Заставляет проверять права и RLS от имени того, кто вызывает SELECT.
CREATE VIEW v_secrets_safe WITH (security_invoker = true) AS
    SELECT id, owner, data FROM secrets;
GRANT SELECT ON v_secrets_safe TO regular_user;

SET ROLE regular_user;
-- Увидит ВСЁ (дыра безопасности, т.к. admin — суперпользователь и обходит RLS):
SELECT 'unsafe view' AS check_name, * FROM v_secrets_unsafe;
-- Увидит ТОЛЬКО свою строку:
SELECT 'safe view'   AS check_name, * FROM v_secrets_safe;
RESET ROLE;

-- ============================================================================
-- 3. Как посмотреть все активные политики в БД и план запроса
-- ============================================================================
SELECT schemaname, tablename, policyname, permissive, roles, cmd, qual, with_check
FROM pg_policies
WHERE tablename = 'secrets';

-- В EXPLAIN видно, что Postgres автоматически добавляет фильтр RLS к запросу:
SET ROLE regular_user;
EXPLAIN (COSTS OFF) SELECT * FROM secrets;
RESET ROLE;
