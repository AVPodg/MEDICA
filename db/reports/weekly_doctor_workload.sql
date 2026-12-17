-- Нагрузка врачей специальности $1 по датам начала недели в интервале [$2, $3).
-- Читаем последнюю обновлённую сводку и сортируем врачей по месту внутри недели.
SELECT week_start, doctor_id, doctor_name, specialty_id, specialty_name,
       total_appointments, completed_appointments, cancelled_appointments,
       cancellation_rate, booked_minutes, workload_rank
FROM weekly_doctor_workload
WHERE specialty_id = $1 AND week_start >= $2::date AND week_start < $3::date
ORDER BY week_start, workload_rank, doctor_id;
