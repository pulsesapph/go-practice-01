-- Самостоятельная часть. Выбран проект «Учебный бэкенд».
SELECT t.id, t.title, t.status, t.priority
FROM tasks t JOIN projects p ON p.id = t.project_id
WHERE p.name = 'Учебный бэкенд' AND t.status <> 'done'
ORDER BY t.priority DESC, t.id ASC;

INSERT INTO projects(name) VALUES ('Аналитика') ON CONFLICT(name) DO NOTHING;
SELECT p.id, p.name, count(t.id) AS tasks_total
FROM projects p LEFT JOIN tasks t ON t.project_id = p.id
GROUP BY p.id, p.name ORDER BY p.id;

DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM projects p LEFT JOIN tasks t ON t.project_id=p.id
        WHERE p.name='Аналитика' GROUP BY p.id HAVING count(t.id)=0
    ) THEN RAISE EXCEPTION 'LEFT JOIN не вернул Аналитику с нулём задач'; END IF;
    RAISE NOTICE 'OK: Аналитика, задач 0';
END $$;
-- Возврат к базовому сценарию: 02_seed → 03_select → 04_mutations → 05_verify.
