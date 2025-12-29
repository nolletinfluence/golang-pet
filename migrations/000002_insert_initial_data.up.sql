INSERT INTO tasks (title, description, completed) 
SELECT 'Изучить GO', 'Пройти базовый курс по GO', true
WHERE NOT EXISTS (SELECT 1 FROM tasks WHERE title = 'Изучить GO');

INSERT INTO tasks (title, description, completed) 
SELECT 'Написать REST API на GO', 'Написать REST API на GO', false
WHERE NOT EXISTS (SELECT 1 FROM tasks WHERE title = 'Написать REST API на GO');

INSERT INTO tasks (title, description, completed) 
SELECT 'Зарелизить REST API на GO', 'Деплой докер компоус', false
WHERE NOT EXISTS (SELECT 1 FROM tasks WHERE title = 'Зарелизить REST API на GO');

