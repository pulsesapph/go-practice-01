-- После 02_seed.sql задача ID=2 — «Написать API».
-- Меняем конкретную строку по PK, не все задачи с одинаковым заголовком.
BEGIN;
UPDATE tasks SET priority=1 WHERE id=2 RETURNING id, title, priority;
ROLLBACK;
-- Откат демонстрационного UPDATE сохраняет исходные данные.
SELECT id, title, priority FROM tasks WHERE id=2;
