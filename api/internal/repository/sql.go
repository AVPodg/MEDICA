package repository

import _ "embed"

//go:embed sql/appointments/book.sql
var sqlBook string

//go:embed sql/appointments/cancel.sql
var sqlCancel string

//go:embed sql/appointments/count_appointments.sql
var sqlCountAppointments string

//go:embed sql/appointments/list_appointments.sql
var sqlListAppointments string

//go:embed sql/appointments/read_appointment.sql
var sqlReadAppointment string

//go:embed sql/appointments/register_and_book.sql
var sqlRegisterAndBook string

//go:embed sql/appointments/reschedule.sql
var sqlReschedule string

//go:embed sql/clinical/close_visit.sql
var sqlCloseVisit string

//go:embed sql/clinical_results/load_conclusions.sql
var sqlLoadConclusions string

//go:embed sql/clinical_results/load_diagnoses.sql
var sqlLoadDiagnoses string

//go:embed sql/clinical_results/load_prescriptions.sql
var sqlLoadPrescriptions string

//go:embed sql/diagnoses/create_diagnosis.sql
var sqlCreateDiagnosis string

//go:embed sql/diagnoses/delete_diagnosis.sql
var sqlDeleteDiagnosis string

//go:embed sql/diagnoses/get_diagnosis.sql
var sqlGetDiagnosis string

//go:embed sql/diagnoses/list_diagnoses.sql
var sqlListDiagnoses string

//go:embed sql/diagnoses/list_diagnoses_count.sql
var sqlListDiagnosesCount string

//go:embed sql/diagnoses/update_diagnosis.sql
var sqlUpdateDiagnosis string

//go:embed sql/doctors/create_doctor.sql
var sqlCreateDoctor string

//go:embed sql/doctors/delete_doctor.sql
var sqlDeleteDoctor string

//go:embed sql/doctors/get_doctor.sql
var sqlGetDoctor string

//go:embed sql/doctors/list_doctors.sql
var sqlListDoctors string

//go:embed sql/doctors/list_doctors_count.sql
var sqlListDoctorsCount string

//go:embed sql/doctors/update_doctor.sql
var sqlUpdateDoctor string

//go:embed sql/patients/create_patient.sql
var sqlCreatePatient string

//go:embed sql/patients/delete_patient.sql
var sqlDeletePatient string

//go:embed sql/patients/get_patient.sql
var sqlGetPatient string

//go:embed sql/patients/list_patients.sql
var sqlListPatients string

//go:embed sql/patients/list_patients_count.sql
var sqlListPatientsCount string

//go:embed sql/patients/update_patient.sql
var sqlUpdatePatient string

//go:embed sql/records/appointment_exists.sql
var sqlAppointmentExists string

//go:embed sql/records/doctor_exists.sql
var sqlDoctorExists string

//go:embed sql/records/patient_exists.sql
var sqlPatientExists string

//go:embed sql/records/specialty_exists.sql
var sqlSpecialtyExists string

//go:embed sql/reports/count_report.sql
var sqlCountReport string

//go:embed sql/reports/page_report.sql
var sqlPageReport string

//go:embed sql/reports/page_report_4.sql
var sqlPageReport4 string

//go:embed sql/reports/page_report_3.sql
var sqlPageReport3 string

//go:embed sql/reports/page_report_1.sql
var sqlPageReport1 string

//go:embed sql/specialties/create_specialty.sql
var sqlCreateSpecialty string

//go:embed sql/specialties/delete_specialty.sql
var sqlDeleteSpecialty string

//go:embed sql/specialties/get_specialty.sql
var sqlGetSpecialty string

//go:embed sql/specialties/list_specialties.sql
var sqlListSpecialties string

//go:embed sql/specialties/list_specialties_count.sql
var sqlListSpecialtiesCount string

//go:embed sql/specialties/update_specialty.sql
var sqlUpdateSpecialty string
