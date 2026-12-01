CREATE TABLE categories (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL UNIQUE
);

INSERT INTO categories (name) VALUES
    ('Еда'),
    ('Транспорт'),
    ('Жильё'),
    ('Развлечения'),
    ('Здоровье'),
    ('Одежда'),
    ('Другое');

CREATE TABLE expenses_new (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    amount REAL NOT NULL,
    description TEXT NOT NULL,
    date TEXT NOT NULL,
    category_id INTEGER NOT NULL REFERENCES categories (id)
);

INSERT INTO expenses_new (id, amount, description, date, category_id)
SELECT e.id, e.amount, e.description, e.date, c.id
FROM expenses e
JOIN categories c ON c.name = 'Другое';

DROP TABLE expenses;

ALTER TABLE expenses_new RENAME TO expenses;
