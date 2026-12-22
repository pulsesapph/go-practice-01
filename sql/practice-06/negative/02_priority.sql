INSERT INTO tasks(project_id,title,priority)
SELECT id,'Приоритет 9',9 FROM projects WHERE name='Учебный бэкенд';
