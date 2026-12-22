-- Только учебные данные tasks_lab: сброс для воспроизводимого повторения.
BEGIN;
DO $$ BEGIN
    IF current_database() <> 'tasks_lab' THEN RAISE EXCEPTION 'Нужна учебная база tasks_lab'; END IF;
END $$;
TRUNCATE TABLE tasks, projects RESTART IDENTITY;
INSERT INTO projects (name) VALUES ('Учебный бэкенд'), ('Мобильный клиент');
INSERT INTO tasks (project_id, title, status, priority)
SELECT p.id, v.title, v.status, v.priority
FROM (VALUES
    (1, 'Учебный бэкенд', 'Изучить Go', 'new', 2),
    (2, 'Учебный бэкенд', 'Написать API', 'new', 3),
    (3, 'Учебный бэкенд', 'Временная задача', 'new', 1),
    (4, 'Мобильный клиент', 'Настроить Flutter', 'done', 2)
) AS v(position, project_name, title, status, priority)
JOIN projects p ON p.name = v.project_name
ORDER BY v.position;
COMMIT;
SELECT (SELECT count(*) FROM projects) AS projects_total,
       (SELECT count(*) FROM tasks) AS tasks_total;
