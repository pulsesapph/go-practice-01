CREATE TEMP TABLE practice06_before AS SELECT count(*) AS total FROM tasks;
BEGIN;
INSERT INTO tasks(project_id,title,priority)
SELECT id,'Проверка отката',1 FROM projects WHERE name='Учебный бэкенд'
RETURNING id, title;
SELECT count(*) AS during_transaction FROM tasks;
ROLLBACK;
DO $$ BEGIN
    IF (SELECT count(*) FROM tasks) <> (SELECT total FROM practice06_before) THEN
        RAISE EXCEPTION 'ROLLBACK не восстановил количество задач';
    END IF;
    RAISE NOTICE 'OK: ROLLBACK сохранил количество задач';
END $$;
DROP TABLE practice06_before;
