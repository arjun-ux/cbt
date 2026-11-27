package models

type ActiveYearInfo struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type ActiveSemesterInfo struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	IsActive bool   `json:"is_active"`
}

type DashboardClassItem struct {
	ID              string `json:"id"`
	Code            string `json:"code"`
	Name            string `json:"name"`
	GradeLevel      int    `json:"grade_level"`
	DepartmentName  string `json:"department_name"`
	DepartmentCode  string `json:"department_code"`
	HomeroomTeacher string `json:"homeroom_teacher"`
	StudentCount    int64  `json:"student_count"`
	Capacity        int    `json:"capacity"`
}

type DashboardSystemStatus struct {
	Database     string `json:"database"`
	Backend      string `json:"backend"`
	ServerStatus string `json:"server_status"`
	JWTStatus    string `json:"jwt_status"`
}

type AdminDashboardStats struct {
	TotalStudents      int64                 `json:"total_students"`
	StudentsByGrade    map[int]int64         `json:"students_by_grade"`
	StudentsSummary    string                `json:"students_summary"`
	TotalTeachers      int64                 `json:"total_teachers"`
	TeachersSummary    string                `json:"teachers_summary"`
	TotalClasses       int64                 `json:"total_classes"`
	ClassesSummary     string                `json:"classes_summary"`
	TotalSubjects      int64                 `json:"total_subjects"`
	TotalDepartments   int64                 `json:"total_departments"`
	ActiveAcademicYear *ActiveYearInfo       `json:"active_academic_year"`
	ActiveSemester     *ActiveSemesterInfo   `json:"active_semester"`
	Classes            []DashboardClassItem  `json:"classes"`
	SystemStatus       DashboardSystemStatus `json:"system_status"`
}

type TeacherDashboardStats struct {
	TeacherName        string               `json:"teacher_name"`
	Specialization     string               `json:"specialization"`
	NIP                string               `json:"nip"`
	HomeroomClass      *DashboardClassItem  `json:"homeroom_class"`
	ClassesCount       int                  `json:"classes_count"`
	TotalStudentsCount int64                `json:"total_students_count"`
	Classes            []DashboardClassItem `json:"classes"`
	ActiveAcademicYear *ActiveYearInfo      `json:"active_academic_year,omitempty"`
	ActiveSemester     *ActiveSemesterInfo  `json:"active_semester,omitempty"`
}

type StudentDashboardStats struct {
	StudentName     string `json:"student_name"`
	NISN            string `json:"nisn"`
	ClassName       string `json:"class_name"`
	GradeLevel      int    `json:"grade_level"`
	DepartmentName  string `json:"department_name"`
	HomeroomTeacher string `json:"homeroom_teacher"`
	TotalClassmates int64  `json:"total_classmates"`
}
