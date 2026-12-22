DO $$ BEGIN
    IF (SELECT count(*) FROM projects) <> 2 OR (SELECT count(*) FROM tasks) <> 4 THEN
        RAISE EXCEPTION 'Ожидалось 2 проекта и 4 задачи';
    END IF;
    IF NOT EXISTS (SELECT 1 FROM tasks WHERE title = 'Изучить Go' AND status = 'done') THEN
        RAISE EXCEPTION 'Не выполнено завершение задачи';
    END IF;
    IF NOT EXISTS (SELECT 1 FROM tasks WHERE title = 'Написать API' AND priority = 2) THEN
        RAISE EXCEPTION 'Не изменён приоритет API';
    END IF;
    IF NOT EXISTS (
        SELECT 1 FROM tasks t JOIN projects p ON p.id = t.project_id
        WHERE t.title = 'Протестировать API' AND p.name = 'Мобильный клиент' AND t.status = 'new'
    ) THEN RAISE EXCEPTION 'Не выполнен INSERT или неверна связь проекта'; END IF;
    IF EXISTS (SELECT 1 FROM tasks WHERE title = 'Временная задача') THEN
        RAISE EXCEPTION 'Не выполнен DELETE';
    END IF;
    IF (SELECT count(*) FROM tasks t JOIN projects p ON p.id = t.project_id) <> 4 THEN
        RAISE EXCEPTION 'JOIN потерял задачи';
    END IF;
    RAISE NOTICE 'OK: 2 проекта, 4 задачи, JOIN, INSERT, UPDATE, DELETE';
END $$;
