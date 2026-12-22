-- Ожидаемые ошибки перехватываются; неожиданное отсутствие запрета — ошибка теста.
DO $$
DECLARE before_projects jsonb; before_tasks jsonb;
BEGIN
    SELECT jsonb_agg(to_jsonb(p) ORDER BY id) INTO before_projects FROM projects p;
    SELECT jsonb_agg(to_jsonb(t) ORDER BY id) INTO before_tasks FROM tasks t;
    BEGIN
        INSERT INTO tasks(project_id,title,priority) VALUES(999999,'Несуществующий проект',2);
        RAISE EXCEPTION 'FK не сработал';
    EXCEPTION WHEN foreign_key_violation THEN RAISE NOTICE 'PASS: foreign key'; END;
    BEGIN
        INSERT INTO tasks(project_id,title,priority)
        SELECT id,'Недопустимый приоритет',9 FROM projects WHERE name='Учебный бэкенд';
        RAISE EXCEPTION 'CHECK приоритета не сработал';
    EXCEPTION WHEN check_violation THEN RAISE NOTICE 'PASS: priority check'; END;
    BEGIN
        INSERT INTO projects(name) VALUES('   ');
        RAISE EXCEPTION 'CHECK имени не сработал';
    EXCEPTION WHEN check_violation THEN RAISE NOTICE 'PASS: project name check'; END;
    BEGIN
        DELETE FROM projects WHERE name='Учебный бэкенд';
        RAISE EXCEPTION 'RESTRICT не сработал';
    EXCEPTION WHEN foreign_key_violation THEN RAISE NOTICE 'PASS: ON DELETE RESTRICT'; END;
    BEGIN
        INSERT INTO projects(name) VALUES('Учебный бэкенд');
        RAISE EXCEPTION 'UNIQUE не сработал';
    EXCEPTION WHEN unique_violation THEN RAISE NOTICE 'PASS: unique project name'; END;
    IF (SELECT count(*) FROM projects) <> 2 OR (SELECT count(*) FROM tasks) <> 4 THEN
        RAISE EXCEPTION 'Неверное количество записей';
    END IF;
    IF before_projects IS DISTINCT FROM (SELECT jsonb_agg(to_jsonb(p) ORDER BY id) FROM projects p)
       OR before_tasks IS DISTINCT FROM (SELECT jsonb_agg(to_jsonb(t) ORDER BY id) FROM tasks t) THEN
        RAISE EXCEPTION 'После ожидаемых ошибок изменились данные';
    END IF;
    RAISE NOTICE 'OK: 5 ограничений действуют, данные остались неизменными';
END $$;
