CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Секция 3.1: Разграничение прав доступа (создание ролей)
DO $$ 
BEGIN
    -- Роль админа уже может существовать из DSN, игнорируем ошибку
    CREATE ROLE admin_db WITH LOGIN PASSWORD 'secure_admin_pass';
EXCEPTION WHEN duplicate_object THEN null;
END $$;

DO $$ BEGIN CREATE ROLE curator WITH LOGIN PASSWORD 'curator_pass'; EXCEPTION WHEN duplicate_object THEN null; END $$;
DO $$ BEGIN CREATE ROLE researcher WITH LOGIN PASSWORD 'researcher_pass'; EXCEPTION WHEN duplicate_object THEN null; END $$;
DO $$ BEGIN CREATE ROLE guide WITH LOGIN PASSWORD 'guide_pass'; EXCEPTION WHEN duplicate_object THEN null; END $$;

-- Создание пользовательских типов
CREATE TYPE loc_type AS ENUM ('storage', 'hall', 'restoration');

-- Таблица сотрудников
CREATE TABLE employees (
    id SERIAL PRIMARY KEY,
    full_name VARCHAR(100) NOT NULL,
    position VARCHAR(50) NOT NULL,
    login VARCHAR(30) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL
);

-- Секция 2.2.1: Авторы
CREATE TABLE authors (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    full_name VARCHAR(150) NOT NULL,
    birth_date DATE,
    death_date DATE,
    bio TEXT,
    country VARCHAR(50),
    CHECK (birth_date IS NULL OR death_date IS NULL OR birth_date <= death_date)
);

-- Секция 2.2.3: Места хранения
CREATE TABLE locations (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    type loc_type NOT NULL,
    responsible_employee_id INT REFERENCES employees(id)
);

-- Секция 2.2.2: Экспонаты
CREATE TABLE exhibits (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    inventory_number VARCHAR(20) UNIQUE NOT NULL,
    title VARCHAR(200) NOT NULL,
    author_id UUID REFERENCES authors(id),
    creation_date VARCHAR(50),
    material VARCHAR(100),
    dimensions VARCHAR(50),
    current_location_id INT REFERENCES locations(id)
);

-- Секция 2.2.4: Коллекции
CREATE TABLE collections (
    id SERIAL PRIMARY KEY,
    name VARCHAR(150) NOT NULL,
    description TEXT,
    curator_id INT REFERENCES employees(id)
);

-- Секция 2.2.5: Связующая таблица экспонатов и коллекций
CREATE TABLE exhibit_collections (
    exhibit_id UUID REFERENCES exhibits(id) ON DELETE CASCADE,
    collection_id INT REFERENCES collections(id) ON DELETE CASCADE,
    PRIMARY KEY (exhibit_id, collection_id)
);

-- Секция 2.2.6: Выставки
CREATE TABLE exhibitions (
    id SERIAL PRIMARY KEY,
    title VARCHAR(200) NOT NULL,
    start_date DATE NOT NULL,
    end_date DATE NOT NULL,
    description TEXT,
    CHECK (end_date >= start_date)
);

-- Таблица журнала реставрации
CREATE TABLE restoration_log (
    id SERIAL PRIMARY KEY,
    exhibit_id UUID REFERENCES exhibits(id) NOT NULL,
    date TIMESTAMP DEFAULT NOW(),
    notes TEXT,
    employee_id INT REFERENCES employees(id)
);

-- Секция 2.2.7: Перемещения
CREATE TABLE movements (
    id SERIAL PRIMARY KEY,
    exhibit_id UUID REFERENCES exhibits(id) NOT NULL,
    from_location_id INT REFERENCES locations(id),
    to_location_id INT REFERENCES locations(id), -- NULL означает списание
    movement_date TIMESTAMP DEFAULT NOW(),
    reason TEXT,
    employee_responsible_id INT REFERENCES employees(id)
);

-- Индексы для оптимизации поиска
CREATE INDEX idx_exhibits_inventory ON exhibits USING btree (inventory_number);
CREATE INDEX idx_exhibits_author ON exhibits USING btree (author_id);
CREATE INDEX idx_exhibits_creation_date ON exhibits USING btree (creation_date);

-- Выдача прав ролям
GRANT ALL PRIVILEGES ON SCHEMA public TO admin_db;
GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA public TO admin_db;
GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA public TO admin_db;

-- Базовый доступ к схеме для остальных ролей
GRANT USAGE ON SCHEMA public TO curator, researcher, guide;

GRANT SELECT, INSERT, UPDATE ON exhibits, movements, locations, restoration_log TO curator;
-- Хранителю необходим доступ к sequences для генерации ID при INSERT
GRANT USAGE, UPDATE ON ALL SEQUENCES IN SCHEMA public TO curator;

GRANT SELECT ON ALL TABLES IN SCHEMA public TO researcher;

GRANT SELECT ON exhibits, authors, exhibitions TO guide;

-- Тестовые данные (Seed)
INSERT INTO employees (id, full_name, position, login, password_hash) VALUES 
(1, 'Иванов И.И.', 'Главный хранитель', 'ivanov_curator', 'hash'),
(2, 'Сидоров А.А.', 'Системный администратор', 'admin', 'hash'),
(3, 'Петрова М.И.', 'Научный сотрудник', 'petrov_researcher', 'hash'),
(4, 'Смирнов В.В.', 'Экскурсовод', 'smirnov_guide', 'hash');
INSERT INTO authors (id, full_name, birth_date, death_date, bio, country) VALUES ('a1b2c3d4-e5f6-7890-1234-567890abcdef', 'Иван Айвазовский', '1817-07-29', '1900-05-02', 'Русский живописец-маринист', 'Российская империя');
INSERT INTO locations (id, name, type, responsible_employee_id) VALUES (1, 'Зал №4. Живопись XIX века', 'hall', 1);
INSERT INTO locations (id, name, type, responsible_employee_id) VALUES (2, 'Хранилище живописи №1', 'storage', 1);
INSERT INTO exhibits (id, inventory_number, title, author_id, creation_date, material, dimensions, current_location_id) VALUES ('c5d6e7f8-1234-5678-90ab-cdef12345678', 'INV-1001', 'Девятый вал', 'a1b2c3d4-e5f6-7890-1234-567890abcdef', '1850', 'Холст, масло', '221 х 332 см', 1);

-- Дополнительные авторы
INSERT INTO authors (id, full_name, birth_date, death_date, bio, country) VALUES 
('b2c3d4e5-f6a7-8901-2345-67890abcdef1', 'Илья Репин', '1844-08-05', '1930-09-29', 'Русский живописец, педагог, профессор', 'Российская империя'),
('c3d4e5f6-a7b8-9012-3456-7890abcdef12', 'Иван Шишкин', '1832-01-25', '1898-03-20', 'Русский художник-пейзажист, рисовальщик', 'Российская империя'),
('d4e5f6a7-b8c9-0123-4567-890abcdef123', 'Виктор Васнецов', '1848-05-15', '1926-07-23', 'Русский художник-живописец и архитектор', 'Российская империя');

-- Дополнительные локации
INSERT INTO locations (id, name, type, responsible_employee_id) VALUES 
(3, 'Зал №5. Русский пейзаж', 'hall', 1),
(4, 'Реставрационная мастерская', 'restoration', 1),
(5, 'Хранилище графики №2', 'storage', 1);

-- Дополнительные экспонаты
INSERT INTO exhibits (id, inventory_number, title, author_id, creation_date, material, dimensions, current_location_id) VALUES 
(uuid_generate_v4(), 'INV-1002', 'Черное море', 'a1b2c3d4-e5f6-7890-1234-567890abcdef', '1881', 'Холст, масло', '149 х 208 см', 1),
(uuid_generate_v4(), 'INV-1003', 'Бурлаки на Волге', 'b2c3d4e5-f6a7-8901-2345-67890abcdef1', '1870-1873', 'Холст, масло', '131.5 х 281 см', 3),
(uuid_generate_v4(), 'INV-1004', 'Запорожцы', 'b2c3d4e5-f6a7-8901-2345-67890abcdef1', '1880-1891', 'Холст, масло', '203 х 358 см', 4),
(uuid_generate_v4(), 'INV-1005', 'Утро в сосновом лесу', 'c3d4e5f6-a7b8-9012-3456-7890abcdef12', '1889', 'Холст, масло', '139 х 213 см', 3),
(uuid_generate_v4(), 'INV-1006', 'Рожь', 'c3d4e5f6-a7b8-9012-3456-7890abcdef12', '1878', 'Холст, масло', '107 х 187 см', 2),
(uuid_generate_v4(), 'INV-1007', 'Богатыри', 'd4e5f6a7-b8c9-0123-4567-890abcdef123', '1881-1898', 'Холст, масло', '295.3 х 446 см', 3),
(uuid_generate_v4(), 'INV-1008', 'Аленушка', 'd4e5f6a7-b8c9-0123-4567-890abcdef123', '1881', 'Холст, масло', '173 х 121 см', 2),
(uuid_generate_v4(), 'INV-1009', 'Эскиз к портрету', 'b2c3d4e5-f6a7-8901-2345-67890abcdef1', '1890', 'Бумага, карандаш', '30 х 40 см', 5),
(uuid_generate_v4(), 'INV-1010', 'Радуга', 'a1b2c3d4-e5f6-7890-1234-567890abcdef', '1873', 'Холст, масло', '102 х 132 см', 4),
(uuid_generate_v4(), 'INV-1011', 'Корабельная роща', 'c3d4e5f6-a7b8-9012-3456-7890abcdef12', '1898', 'Холст, масло', '165 х 252 см', 3),
(uuid_generate_v4(), 'INV-1012', 'Неизвестный пейзаж', NULL, 'XIX век', 'Дерево, масло', '45 х 60 см', NULL); -- Списан/Архив

-- Дополнительный автор
INSERT INTO authors (id, full_name, birth_date, death_date, bio, country) VALUES 
('e5f6a7b8-c9d0-1234-5678-90abcdef1234', 'Василий Суриков', '1848-01-24', '1916-03-19', 'Русский живописец, мастер масштабных исторических полотен', 'Российская империя');

-- Выставки
INSERT INTO exhibitions (title, start_date, end_date, description) VALUES 
('Шедевры русской живописи XIX века', '2026-06-01', '2026-09-01', 'Масштабная экспозиция главных шедевров русского искусства.'),
('Маринисты: от Айвазовского до наших дней', '2026-01-15', '2026-05-15', 'Тематическая выставка, посвященная морским пейзажам и водной стихии.');

-- Коллекции (для Отчетов и группировки)
INSERT INTO collections (name, description, curator_id) VALUES 
('Золотой фонд живописи', 'Самые ценные и известные живописные полотна музея', 1),
('Русская графика', 'Коллекция эскизов, набросков и графических работ', 1);

-- Привязка экспонатов к коллекциям
INSERT INTO exhibit_collections (exhibit_id, collection_id) VALUES 
('c5d6e7f8-1234-5678-90ab-cdef12345678', (SELECT id FROM collections WHERE name = 'Золотой фонд живописи')),
((SELECT id FROM exhibits WHERE inventory_number = 'INV-1003'), (SELECT id FROM collections WHERE name = 'Золотой фонд живописи')),
((SELECT id FROM exhibits WHERE inventory_number = 'INV-1009'), (SELECT id FROM collections WHERE name = 'Русская графика'));

-- Перемещения (история бытования экспонатов)
INSERT INTO movements (exhibit_id, from_location_id, to_location_id, movement_date, reason, employee_responsible_id) VALUES 
('c5d6e7f8-1234-5678-90ab-cdef12345678', 2, 1, '2025-10-15 10:00:00', 'Выдача в постоянную экспозицию', 1),
((SELECT id FROM exhibits WHERE inventory_number = 'INV-1003'), 2, 3, '2026-02-10 11:30:00', 'Подготовка к выставке', 1),
((SELECT id FROM exhibits WHERE inventory_number = 'INV-1004'), 2, 4, '2026-05-20 14:00:00', 'Плановая реставрация холста', 1),
((SELECT id FROM exhibits WHERE inventory_number = 'INV-1009'), 5, 4, '2026-05-22 09:15:00', 'Реставрация бумажной основы', 1),
((SELECT id FROM exhibits WHERE inventory_number = 'INV-1012'), 2, NULL, '2026-05-25 16:00:00', 'Списание по акту утраты/порчи', 1);