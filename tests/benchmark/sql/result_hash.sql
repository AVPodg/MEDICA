SELECT coalesce(jsonb_agg(to_jsonb(result)), '[]'::jsonb) FROM ({{query}}) AS result
