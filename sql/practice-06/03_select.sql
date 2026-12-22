SELECT id, name, created_at FROM projects ORDER BY id;
SELECT id, project_id, title, status, priority FROM tasks ORDER BY id;

SELECT id, title, priority FROM tasks
WHERE status = 'new' AND priority >= 2
ORDER BY priority DESC, id ASC;

SELECT t.id, t.title, p.name AS project_name, t.status, t.priority
FROM tasks t JOIN projects p ON p.id = t.project_id
ORDER BY p.name, t.id;

SELECT p.name, count(t.id) AS tasks_total
FROM projects p LEFT JOIN tasks t ON t.project_id = p.id
GROUP BY p.id, p.name ORDER BY p.name;
