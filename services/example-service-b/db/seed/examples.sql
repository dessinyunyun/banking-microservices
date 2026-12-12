INSERT INTO note (id, title, content, created_at, updated_at)
SELECT '00000000-0000-4000-8000-000000000001', 'Example Note', 'Optional development seed', UTC_TIMESTAMP(6), UTC_TIMESTAMP(6)
WHERE NOT EXISTS (SELECT 1 FROM note WHERE id = '00000000-0000-4000-8000-000000000001');
