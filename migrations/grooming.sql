DROP DATABASE IF EXISTS grooming_salon;
CREATE DATABASE grooming_salon
    DEFAULT CHARACTER SET utf8mb4
    DEFAULT COLLATE utf8mb4_unicode_ci;

USE grooming_salon;

CREATE TABLE users (
    user_id INT NOT NULL AUTO_INCREMENT PRIMARY KEY,
    username VARCHAR(50) NOT NULL UNIQUE,
    password VARCHAR(255) NOT NULL,
    role VARCHAR(20) NOT NULL DEFAULT 'user'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE clients (
    client_id INT NOT NULL AUTO_INCREMENT PRIMARY KEY,
    full_name VARCHAR(100) NOT NULL,
    phone VARCHAR(20) NOT NULL UNIQUE,
    email VARCHAR(100),
    address TEXT,
    registration_date DATE NOT NULL,
    discount_card TINYINT(1) NOT NULL DEFAULT 0
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE pets (
    pet_id INT NOT NULL AUTO_INCREMENT PRIMARY KEY,
    client_id INT NOT NULL,
    name VARCHAR(50) NOT NULL,
    species VARCHAR(30) NOT NULL,
    breed VARCHAR(50),
    birth_date DATE,
    weight_kg DECIMAL(5,2),
    is_aggressive TINYINT(1) NOT NULL DEFAULT 0,
    special_notes TEXT,
    photo_url TEXT,
    FOREIGN KEY (client_id) REFERENCES clients(client_id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE groomers (
    groomer_id INT NOT NULL AUTO_INCREMENT PRIMARY KEY,
    full_name VARCHAR(100) NOT NULL,
    phone VARCHAR(20),
    hire_date DATE NOT NULL,
    specialization VARCHAR(100),
    experience_years INT NOT NULL DEFAULT 0,
    is_active TINYINT(1) NOT NULL DEFAULT 1
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE services (
    service_id INT NOT NULL AUTO_INCREMENT PRIMARY KEY,
    service_name VARCHAR(100) NOT NULL,
    description TEXT,
    duration_minutes INT NOT NULL,
    price DECIMAL(10,2) NOT NULL,
    category VARCHAR(50)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE appointments (
    appointment_id INT NOT NULL AUTO_INCREMENT PRIMARY KEY,
    pet_id INT NOT NULL,
    groomer_id INT NOT NULL,
    service_id INT NOT NULL,
    appointment_date DATE NOT NULL,
    appointment_time TIME NOT NULL,
    status VARCHAR(30) NOT NULL DEFAULT 'Запланировано',
    total_price DECIMAL(10,2),
    notes TEXT,
    FOREIGN KEY (pet_id) REFERENCES pets(pet_id) ON DELETE CASCADE,
    FOREIGN KEY (groomer_id) REFERENCES groomers(groomer_id),
    FOREIGN KEY (service_id) REFERENCES services(service_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE supplies (
    supply_id INT NOT NULL AUTO_INCREMENT PRIMARY KEY,
    supply_name VARCHAR(100) NOT NULL,
    quantity INT NOT NULL DEFAULT 0,
    unit VARCHAR(20),
    price_per_unit DECIMAL(10,2)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE appointment_supplies (
    appointment_id INT NOT NULL,
    supply_id INT NOT NULL,
    quantity_used INT NOT NULL,
    PRIMARY KEY (appointment_id, supply_id),
    FOREIGN KEY (appointment_id) REFERENCES appointments(appointment_id) ON DELETE CASCADE,
    FOREIGN KEY (supply_id) REFERENCES supplies(supply_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

INSERT INTO clients (full_name, phone, email, address, registration_date, discount_card) VALUES
('Анна Смирнова', '+7-912-345-67-01', 'anna.s@mail.ru', 'ул. Ленина, 12', '2025-01-10', 1),
('Игорь Петров', '+7-913-555-12-34', 'igor.p@yandex.ru', 'пр. Мира, 8', '2025-01-15', 0),
('Елена Козлова', '+7-914-777-88-99', 'elena.k@gmail.com', 'ул. Гагарина, 3', '2025-02-01', 1),
('Дмитрий Иванов', '+7-915-222-33-44', 'dima.i@bk.ru', 'пер. Школьный, 7', '2025-02-10', 0),
('Ольга Морозова', '+7-916-333-44-55', 'olga.m@mail.ru', 'ул. Пушкина, 15', '2025-02-20', 1),
('Сергей Васильев', '+7-917-444-55-66', 'sergey.v@gmail.com', 'пр. Победы, 1', '2025-03-01', 0),
('Наталья Соколова', '+7-918-555-66-77', 'nat.s@yandex.ru', 'ул. Советская, 22', '2025-03-05', 1),
('Михаил Тихонов', '+7-919-666-77-88', 'mikhail.t@bk.ru', 'ул. Садовая, 9', '2025-03-10', 0),
('Татьяна Кузнецова', '+7-920-777-88-99', 'tat.k@mail.ru', 'пер. Лесной, 4', '2025-03-12', 1),
('Алексей Федоров', '+7-921-888-99-00', 'alex.f@gmail.com', 'ул. Солнечная, 6', '2025-03-15', 0);

INSERT INTO pets (client_id, name, species, breed, birth_date, weight_kg, is_aggressive, special_notes) VALUES
(1, 'Рекс', 'dog', 'Немецкая овчарка', '2020-05-10', 32.5, 0, 'Любит игрушки'),
(1, 'Мурка', 'cat', 'Британская', '2021-07-15', 4.2, 1, 'Не любит чужих'),
(2, 'Барсик', 'cat', 'Дворовой', '2022-01-20', 3.8, 0, NULL),
(3, 'Джек', 'dog', 'Джек-рассел терьер', '2019-11-01', 7.0, 0, 'Боится фена'),
(3, 'Люси', 'dog', 'Йоркширский терьер', '2020-09-12', 3.2, 0, NULL),
(4, 'Граф', 'dog', 'Лабрадор', '2018-03-25', 36.0, 0, 'Любит плавать'),
(5, 'Симба', 'cat', 'Мейн-кун', '2020-06-18', 8.5, 0, 'Пушистый, нужна тщательная выческа'),
(5, 'Челси', 'dog', 'Пудель', '2021-02-14', 5.0, 0, 'Стрижка каждые 2 мес'),
(6, 'Бакс', 'dog', 'Бультерьер', '2019-08-22', 22.0, 1, 'Агрессия к другим собакам'),
(7, 'Тори', 'cat', 'Сфинкс', '2021-12-01', 3.0, 0, 'Чувствительная кожа'),
(8, 'Зевс', 'dog', 'Чау-чау', '2020-10-30', 28.0, 0, 'Сильно линяет'),
(9, 'Мила', 'dog', 'Мопс', '2022-03-05', 6.5, 0, 'Проблемы с дыханием'),
(9, 'Боня', 'cat', 'Персидская', '2020-04-16', 4.7, 0, 'Нужна ежедневная выческа'),
(10, 'Арчи', 'dog', 'Такса', '2021-06-09', 9.5, 0, NULL);

INSERT INTO groomers (full_name, phone, hire_date, specialization, experience_years, is_active) VALUES
('Мария Иванова', '+7-900-111-22-33', '2024-01-15', 'Универсал (стрижка, мытье)', 5, 1),
('Екатерина Петрова', '+7-900-222-33-44', '2024-03-01', 'Вычесывание, SPA-уход', 3, 1),
('Андрей Смирнов', '+7-900-333-44-55', '2024-06-10', 'Стрижка собак крупных пород', 7, 1),
('Ольга Васильева', '+7-900-444-55-66', '2024-09-20', 'Гигиена (когти, уши)', 2, 0);

INSERT INTO services (service_name, description, duration_minutes, price, category) VALUES
('Стрижка собаки (мелкая)', 'Гигиеническая или модельная стрижка до 10 кг', 90, 2500.00, 'Стрижка'),
('Стрижка собаки (крупная)', 'Стрижка собак от 10 кг', 120, 4000.00, 'Стрижка'),
('Стрижка кота', 'Стрижка кота (без наркоза)', 60, 3000.00, 'Стрижка'),
('Вычесывание колтунов', 'Тщательное вычесывание шерсти', 60, 2000.00, 'Вычесывание'),
('Мытьё и сушка', 'Шампунь, кондиционер, сушка феном', 45, 1500.00, 'Мытьё'),
('Чистка ушей и стрижка когтей', 'Гигиеническая процедура', 30, 1000.00, 'Гигиена'),
('SPA-уход для шерсти', 'Маска, бальзам, массаж', 60, 2500.00, 'SPA'),
('Комплексный уход', 'Стрижка + мытье + вычесывание', 150, 5000.00, 'Комплекс');

INSERT INTO appointments (pet_id, groomer_id, service_id, appointment_date, appointment_time, status, total_price, notes) VALUES
(1, 1, 1, '2026-06-01', '10:00', 'Выполнено', 2500.00, 'Хорошо себя вел'),
(2, 3, 3, '2026-06-01', '11:30', 'Выполнено', 3000.00, 'Немного нервничал'),
(3, 2, 5, '2026-06-02', '09:00', 'Запланировано', 1500.00, NULL),
(4, 1, 8, '2026-06-02', '13:00', 'Запланировано', 5000.00, NULL),
(5, 3, 1, '2026-06-03', '10:30', 'Выполнено', 2500.00, 'Сделали стрижку "под льва"'),
(6, 4, 6, '2026-06-03', '12:00', 'Отменено', 1000.00, 'Клиент отменил за 2 часа'),
(7, 2, 4, '2026-06-04', '11:00', 'Выполнено', 2000.00, 'Много колтунов'),
(8, 1, 2, '2026-06-04', '14:30', 'Запланировано', 4000.00, NULL),
(9, 3, 2, '2026-06-05', '09:30', 'Выполнено', 4000.00, 'Работали с осторожностью (агрессия)'),
(10, 2, 7, '2026-06-05', '11:45', 'Выполнено', 2500.00, 'Кожа увлажнена'),
(1, 1, 5, '2026-06-06', '10:00', 'Запланировано', 1500.00, 'Только мытье'),
(3, 4, 6, '2026-06-06', '12:15', 'Выполнено', 1000.00, 'Обработали когти'),
(5, 3, 3, '2026-06-07', '09:00', 'Выполнено', 3000.00, 'Стрижка под "египетского сфинкса"'),
(7, 1, 1, '2026-06-07', '11:30', 'Запланировано', 2500.00, NULL),
(9, 2, 8, '2026-06-08', '13:00', 'Выполнено', 5000.00, 'Полный комплекс'),
(11, 3, 2, '2026-06-08', '15:30', 'Запланировано', 4000.00, NULL),
(12, 1, 1, '2026-06-09', '10:00', 'Выполнено', 2500.00, 'Мопс вел себя спокойно'),
(13, 2, 4, '2026-06-09', '12:00', 'Выполнено', 2000.00, 'Вычесали перса'),
(14, 4, 6, '2026-06-10', '09:30', 'Запланировано', 1000.00, NULL),
(2, 1, 5, '2026-06-10', '11:00', 'Выполнено', 1500.00, 'Кот мылся хорошо');

INSERT INTO supplies (supply_name, quantity, unit, price_per_unit) VALUES
('Шампунь для собак (1л)', 5, 'л', 800.00),
('Шампунь для кошек (1л)', 3, 'л', 900.00),
('Кондиционер для шерсти (1л)', 4, 'л', 750.00),
('Спрей-антиколтун', 10, 'шт', 350.00),
('Когтерезка (большая)', 6, 'шт', 450.00),
('Когтерезка (маленькая)', 8, 'шт', 300.00);

INSERT INTO appointment_supplies (appointment_id, supply_id, quantity_used) VALUES
(1, 1, 1),
(2, 2, 1),
(3, 1, 1),
(4, 3, 1),
(5, 4, 2),
(6, 5, 1),
(7, 4, 3),
(8, 1, 2),
(9, 2, 1),
(10, 3, 1);
