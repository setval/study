-- ============================================================================
-- Пример 2: Multi-tenant приложение (контекст через переменные сессии)
-- ============================================================================
-- В реальных веб-приложениях (Go, Python, Node.js) бэкенд обычно ходит в БД
-- под одной технической ролью (через connection pool, например PgBouncer),
-- а не создаёт роль Postgres на каждого конечного пользователя.
--
-- Решение: передавать ID клиента/пользователя через локальную настройку
-- транзакции: SET LOCAL app.tenant_id = '1';
-- Второй аргумент `true` в current_setting('app.tenant_id', true)
-- возвращает NULL вместо ошибки, если переменная ещё не задана.
-- ============================================================================

-- 0. Подготовка окружения
DROP TABLE IF EXISTS orders CASCADE;

DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'app_user') THEN
        CREATE ROLE app_user LOGIN PASSWORD 'app_secret';
    END IF;
END $$;

-- 1. Таблица заказов нескольких компаний (tenants)
CREATE TABLE orders (
    id        SERIAL PRIMARY KEY,
    tenant_id INT  NOT NULL,
    item      TEXT NOT NULL,
    amount    NUMERIC(10, 2) NOT NULL
);

-- Индекс по tenant_id важен для производительности RLS!
CREATE INDEX idx_orders_tenant_id ON orders (tenant_id);

INSERT INTO orders (tenant_id, item, amount) VALUES
    (1, 'Ноутбук',   1500.00),
    (1, 'Монитор',    400.00),
    (2, 'Сервер',    5200.00),
    (2, 'Коммутатор', 800.00);

GRANT SELECT, INSERT, UPDATE, DELETE ON orders TO app_user;
GRANT USAGE, SELECT ON SEQUENCE orders_id_seq TO app_user;

-- 2. Включаем RLS
ALTER TABLE orders ENABLE ROW LEVEL SECURITY;

-- 3. Единая политика FOR ALL (покрывает SELECT, INSERT, UPDATE, DELETE)
-- NULLIF(..., '') защищает от пустой строки после RESET/SET LOCAL
CREATE POLICY tenant_isolation_policy ON orders
    FOR ALL
    TO app_user
    USING (
        tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::INT
    )
    WITH CHECK (
        tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::INT
    );

-- ============================================================================
-- 4. Проверка работы
-- ============================================================================
SET ROLE app_user;

-- Без установленного tenant_id не вернётся ни одной строки (безопасно по умолчанию)
SELECT * FROM orders;

-- Запрос от имени Tenant 1 в транзакции (SET LOCAL действует до COMMIT/ROLLBACK)
BEGIN;
    SET LOCAL app.tenant_id = '1';
    SELECT * FROM orders;
COMMIT;

-- После COMMIT переменная сброшена — снова 0 строк (важно для connection pool!)
SELECT * FROM orders;

-- Запрос и вставка от имени Tenant 2
BEGIN;
    SET LOCAL app.tenant_id = '2';
    INSERT INTO orders (tenant_id, item, amount) VALUES (2, 'Кабель', 25.00);
    SELECT * FROM orders;
COMMIT;

RESET ROLE;
