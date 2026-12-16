SELECT table_name, jsonb_array_length(original_rows) FROM history_before ORDER BY table_name
