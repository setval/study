-- ============================================================================
-- Пример 3: Комбинирование политик — PERMISSIVE (OR) vs RESTRICTIVE (AND)
-- ============================================================================
-- По умолчанию все политики создаются как AS PERMISSIVE и объединяются через OR:
--   достаточно, чтобы сработала ХОТЯ БЫ ОДНА разрешающая политика.
--
-- Политики AS RESTRICTIVE объединяются через AND со всеми остальными:
--   строка доступна только если выполнены ВСЕ restrictive-политики
--   И хотя бы одна permissive-политика.
--
-- Типичный кейс:
--   1. Жёсткая изоляция по tenant_id (RESTRICTIVE — нельзя обойти ни при каких условиях)
--   2. Внутри тенанта: пользователь видит либо свои статьи, либо опубликованные (PERMISSIVE)
--   3. Архивные/удалённые строки скрыты (RESTRICTIVE)
-- ============================================================================

DROP TABLE IF EXISTS articles CASCADE;

DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'app_user') THEN
        CREATE ROLE app_user LOGIN PASSWORD 'app_secret';
    END IF;
END $$;

CREATE TABLE articles (
    id          SERIAL PRIMARY KEY,
    tenant_id   INT     NOT NULL,
    author_id   INT     NOT NULL,
    title       TEXT    NOT NULL,
    is_published BOOLEAN NOT NULL DEFAULT false,
    is_deleted  BOOLEAN NOT NULL DEFAULT false
);

INSERT INTO articles (tenant_id, author_id, title, is_published, is_deleted) VALUES
    (1, 10, 'Опубликовано автором 10 (tenant 1)', true,  false),
    (1, 10, 'Черновик автора 10 (tenant 1)',     false, false),
    (1, 20, 'Опубликовано автором 20 (tenant 1)', true,  false),
    (1, 20, 'Черновик автора 20 (tenant 1)',     false, false),
    (1, 10, 'Удалённая статья (tenant 1)',        true,  true),
    (2, 10, 'Статья в другом тенанте (tenant 2)', true,  false);

GRANT SELECT ON articles TO app_user;

ALTER TABLE articles ENABLE ROW LEVEL SECURITY;

-- 1) RESTRICTIVE: строгая изоляция по тенанту (AND)
CREATE POLICY restrict_by_tenant ON articles
    AS RESTRICTIVE
    FOR SELECT
    TO app_user
    USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::INT);

-- 2) RESTRICTIVE: скрываем мягко удалённые записи (AND)
CREATE POLICY restrict_not_deleted ON articles
    AS RESTRICTIVE
    FOR SELECT
    TO app_user
    USING (is_deleted = false);

-- 3) PERMISSIVE: видно, если статья опубликована (OR)
CREATE POLICY allow_published ON articles
    AS PERMISSIVE
    FOR SELECT
    TO app_user
    USING (is_published = true);

-- 4) PERMISSIVE: видно, если текущий пользователь — автор (OR)
CREATE POLICY allow_author ON articles
    AS PERMISSIVE
    FOR SELECT
    TO app_user
    USING (author_id = NULLIF(current_setting('app.user_id', true), '')::INT);

-- Итоговое условие, которое Postgres подставит в запрос:
--   (tenant_id = current_tenant)
--   AND (is_deleted = false)
--   AND (is_published = true OR author_id = current_user)

-- ============================================================================
-- Проверка
-- ============================================================================
SET ROLE app_user;

-- Пользователь 10 в тенанте 1 увидит:
--   - свою опубликованную (id=1)
--   - свой черновик (id=2)
--   - чужую опубликованную (id=3)
-- НЕ увидит: чужой черновик (id=4), удалённую (id=5), чужой тенант (id=6).
BEGIN;
    SET LOCAL app.tenant_id = '1';
    SET LOCAL app.user_id   = '10';
    SELECT id, tenant_id, author_id, title, is_published, is_deleted
    FROM articles
    ORDER BY id;
COMMIT;

RESET ROLE;
