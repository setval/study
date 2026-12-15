-- ============================================================================
-- Пример 1: Базовый RLS на основе ролей PostgreSQL (current_user)
-- ============================================================================
-- Сценарий: таблица документов (documents).
--   - Обычный пользователь видит только свои документы и может создавать/менять
--     только свои.
--   - Менеджер (role_manager) видит документы своего отдела.
--   - Когда RLS включён, но политик нет — доступ запрещён всем (кроме владельца
--     таблицы и суперпользователей).
-- ============================================================================

-- 0. Подготовка чистого окружения
DROP TABLE IF EXISTS documents CASCADE;

DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'alice') THEN
        CREATE ROLE alice LOGIN PASSWORD 'alice';
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'bob') THEN
        CREATE ROLE bob LOGIN PASSWORD 'bob';
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'manager_sales') THEN
        CREATE ROLE manager_sales LOGIN PASSWORD 'manager';
    END IF;
END $$;

-- 1. Создаём таблицу
CREATE TABLE documents (
    id         SERIAL PRIMARY KEY,
    title      TEXT NOT NULL,
    department TEXT NOT NULL,
    owner      TEXT NOT NULL DEFAULT current_user
);

INSERT INTO documents (title, department, owner) VALUES
    ('Отчёт Alice по продажам',   'sales', 'alice'),
    ('Черновик Alice',             'sales', 'alice'),
    ('План Bob по маркетингу',     'marketing', 'bob'),
    ('Контракт Bob (продажи)',     'sales', 'bob');

-- Выдаём базовые права на таблицу (без GRANT к таблице не пустит ещё до RLS)
GRANT SELECT, INSERT, UPDATE, DELETE ON documents TO alice, bob, manager_sales;
GRANT USAGE, SELECT ON SEQUENCE documents_id_seq TO alice, bob, manager_sales;

-- 2. Включаем RLS на таблице
ALTER TABLE documents ENABLE ROW LEVEL SECURITY;

-- 3. Политики доступа

-- Политика для SELECT: владелец видит свои строки
CREATE POLICY select_own_documents ON documents
    FOR SELECT
    TO alice, bob
    USING (owner = current_user);

-- Политика для SELECT: менеджер отдела sales видит все строки отдела sales
CREATE POLICY select_department_documents ON documents
    FOR SELECT
    TO manager_sales
    USING (department = 'sales');

-- Политика для INSERT: пользователь может вставлять строку, только если owner = current_user
-- (Для INSERT используется WITH CHECK, а не USING)
CREATE POLICY insert_own_documents ON documents
    FOR INSERT
    TO alice, bob
    WITH CHECK (owner = current_user);

-- Политика для UPDATE:
--   USING      — какие строки пользователь вообще видит для обновления
--   WITH CHECK — каким условиям должна удовлетворять строка ПОСЛЕ обновления
--   (чтобы alice не могла переписать owner на 'bob')
CREATE POLICY update_own_documents ON documents
    FOR UPDATE
    TO alice, bob
    USING (owner = current_user)
    WITH CHECK (owner = current_user);

-- Политика для DELETE: можно удалять только свои строки
CREATE POLICY delete_own_documents ON documents
    FOR DELETE
    TO alice, bob
    USING (owner = current_user);

-- ============================================================================
-- 4. Проверка работы под разными ролями
-- ============================================================================

-- От имени alice: увидит только 2 своих документа
SET ROLE alice;
SELECT current_user, id, title, department, owner FROM documents;

-- Попытка вставить документ от имени bob (должна завершиться ошибкой RLS!)
-- Раскомментируйте для проверки:
-- INSERT INTO documents (title, department, owner) VALUES ('Подлог', 'sales', 'bob');

-- Успешная вставка своего документа
INSERT INTO documents (title, department) VALUES ('Новая заметка Alice', 'sales');
SELECT id, title, owner FROM documents;
RESET ROLE;

-- От имени bob: увидит только 2 своих документа
SET ROLE bob;
SELECT current_user, id, title, department, owner FROM documents;
RESET ROLE;

-- От имени manager_sales: увидит все документы отдела 'sales' (и Alice, и Bob)
SET ROLE manager_sales;
SELECT current_user, id, title, department, owner FROM documents;
RESET ROLE;
