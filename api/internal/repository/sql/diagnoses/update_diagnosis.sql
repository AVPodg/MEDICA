UPDATE diagnosis
  -- При частичном обновлении пропущенное поле приходит как NULL.
  -- COALESCE берёт первое значение, отличное от NULL, сохраняя прежнее поле.
  SET code = COALESCE($1, code),
      name = COALESCE($2, name)
  WHERE diagnosis_id = $3
  RETURNING
    diagnosis_id,
    code,
    name
