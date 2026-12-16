SELECT EXISTS (SELECT FROM appointment WHERE appointment_id = $1)
