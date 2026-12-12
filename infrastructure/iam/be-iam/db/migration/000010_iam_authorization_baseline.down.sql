-- These permission are mandatory runtime authorization state. Removing them
-- could destroy administrator-managed grants and history created after the
-- upgrade, so downgrade deliberately preserves the data.
SELECT 1;
