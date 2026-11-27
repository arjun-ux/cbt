package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"strings"
)

const baseURL = "http://localhost:8081/api/v1"

type ApiResponse struct {
	Success bool            `json:"success"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
	Error   interface{}     `json:"error"`
}

type LoginData struct {
	Token string `json:"token"`
	User  struct {
		ID       string   `json:"id"`
		Username string   `json:"username"`
		Roles    []string `json:"roles"`
	} `json:"user"`
}

func main() {
	fmt.Println("=================================================================")
	fmt.Println("   CBT PURE: INTEGRATION TEST CRUD & IMPORT GURU & SISWA        ")
	fmt.Println("=================================================================")

	// 1. Login sebagai Super Admin
	token := login("superadmin", "Admin123!")
	fmt.Println("[PASS] Berhasil login sebagai Admin.")

	// 2. Test Download CSV Template
	testDownloadTemplates(token)

	// 3. Test CRUD Guru
	testCRUDTeacher(token)

	// 4. Test CRUD Siswa
	testCRUDStudent(token)

	// 5. Test Import CSV Guru
	testImportTeacher(token)

	// 6. Test Import CSV Siswa
	testImportStudent(token)

	fmt.Println("\n=================================================================")
	fmt.Println("  SELURUH PENGUJIAN CRUD & IMPORT GURU/SISWA LULUS 100%!        ")
	fmt.Println("=================================================================")
}

func login(identifier, password string) string {
	payload, _ := json.Marshal(map[string]string{
		"identifier": identifier,
		"password":   password,
	})

	resp, err := http.Post(baseURL+"/auth/login", "application/json", bytes.NewBuffer(payload))
	if err != nil {
		fatal("Login gagal terhubung:", err)
	}
	defer resp.Body.Close()

	var apiResp ApiResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		fatal("Decode login gagal:", err)
	}

	if !apiResp.Success {
		fatal("Login gagal:", apiResp.Message)
	}

	var ld LoginData
	_ = json.Unmarshal(apiResp.Data, &ld)
	return ld.Token
}

func testDownloadTemplates(token string) {
	fmt.Println("\n--- [1] Menguji Unduh Template CSV ---")
	for _, role := range []string{"teacher", "student"} {
		req, _ := http.NewRequest("GET", baseURL+"/users/import/template?role="+role, nil)
		req.Header.Set("Authorization", "Bearer "+token)

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			fatal("Gagal unduh template:", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			fatal(fmt.Sprintf("Status code template %s: %d", role, resp.StatusCode))
		}

		body, _ := io.ReadAll(resp.Body)
		if len(body) == 0 {
			fatal(fmt.Sprintf("Template %s kosong", role))
		}
		fmt.Printf("  -> [PASS] Template %s terunduh (%d bytes, header: %s)\n", role, len(body), strings.Split(string(body), "\r\n")[0])
	}
}

func testCRUDTeacher(token string) {
	fmt.Println("\n--- [2] Menguji CRUD Guru (Teacher) ---")

	// CREATE TEACHER
	createPayload, _ := json.Marshal(map[string]interface{}{
		"username":        "guru.dewi",
		"full_name":       "Dewi Lestari, S.Pd.",
		"email":           "dewi.lestari@smp.sch.id",
		"password":        "Guru123!",
		"phone":           "081234567800",
		"role":            "teacher",
		"employee_number": "199001012015012001",
		"specialization":  "Ilmu Pengetahuan Alam (IPA)",
		"bio":             "Guru Pengampu IPA Kelas 7",
	})

	req, _ := http.NewRequest("POST", baseURL+"/users", bytes.NewBuffer(createPayload))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		fatal("Create teacher error:", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		fatal(fmt.Sprintf("Create teacher expected 201, got %d: %s", resp.StatusCode, string(body)))
	}

	var res ApiResponse
	_ = json.NewDecoder(resp.Body).Decode(&res)

	var teacher struct {
		ID             string `json:"id"`
		Username       string `json:"username"`
		FullName       string `json:"full_name"`
		TeacherProfile *struct {
			EmployeeNumber string `json:"employee_number"`
			Specialization string `json:"specialization"`
		} `json:"teacher_profile"`
	}
	_ = json.Unmarshal(res.Data, &teacher)
	fmt.Printf("  -> [PASS] Guru berhasil dibuat: %s (ID: %s, NIP: %s, Mapel: %s)\n",
		teacher.FullName, teacher.ID, teacher.TeacherProfile.EmployeeNumber, teacher.TeacherProfile.Specialization)

	// GET TEACHER DETAIL
	reqGet, _ := http.NewRequest("GET", baseURL+"/users/"+teacher.ID, nil)
	reqGet.Header.Set("Authorization", "Bearer "+token)
	respGet, err := http.DefaultClient.Do(reqGet)
	if err != nil || respGet.StatusCode != http.StatusOK {
		fatal("Get teacher detail error:", err)
	}
	respGet.Body.Close()
	fmt.Println("  -> [PASS] Detail guru berhasil diambil.")

	// UPDATE TEACHER
	updatePayload, _ := json.Marshal(map[string]interface{}{
		"full_name":       "Dr. Dewi Lestari, M.Pd.",
		"status":          "active",
		"employee_number": "199001012015012001",
		"specialization":  "Fisika & Kimia SMP",
	})
	reqPut, _ := http.NewRequest("PUT", baseURL+"/users/"+teacher.ID, bytes.NewBuffer(updatePayload))
	reqPut.Header.Set("Content-Type", "application/json")
	reqPut.Header.Set("Authorization", "Bearer "+token)
	respPut, err := http.DefaultClient.Do(reqPut)
	if err != nil || respPut.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(respPut.Body)
		fatal("Update teacher error:", string(body))
	}
	respPut.Body.Close()
	fmt.Println("  -> [PASS] Data profil guru berhasil diperbarui.")

	// DELETE TEACHER
	reqDel, _ := http.NewRequest("DELETE", baseURL+"/users/"+teacher.ID, nil)
	reqDel.Header.Set("Authorization", "Bearer "+token)
	respDel, err := http.DefaultClient.Do(reqDel)
	if err != nil || respDel.StatusCode != http.StatusOK {
		fatal("Delete teacher error:", err)
	}
	respDel.Body.Close()
	fmt.Println("  -> [PASS] Guru berhasil dinonaktifkan/dihapus.")
}

func testCRUDStudent(token string) {
	fmt.Println("\n--- [3] Menguji CRUD Siswa (Student) ---")

	// CREATE STUDENT
	createPayload, _ := json.Marshal(map[string]interface{}{
		"username":            "siswa.budi",
		"full_name":           "Budi Pratama",
		"email":               "budi.pratama@siswa.smp.sch.id",
		"password":            "Siswa123!",
		"phone":               "085811223344",
		"role":                "student",
		"student_number":      "0091234567",
		"gender":              "L",
		"birth_date":          "2013-05-10",
		"current_grade_level": 7,
		"class_name":          "7A",
		"address":             "Jl. Sudirman No. 12",
	})

	req, _ := http.NewRequest("POST", baseURL+"/users", bytes.NewBuffer(createPayload))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		fatal("Create student error:", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		fatal(fmt.Sprintf("Create student expected 201, got %d: %s", resp.StatusCode, string(body)))
	}

	var res ApiResponse
	_ = json.NewDecoder(resp.Body).Decode(&res)

	var student struct {
		ID             string `json:"id"`
		Username       string `json:"username"`
		FullName       string `json:"full_name"`
		StudentProfile *struct {
			StudentNumber     string `json:"student_number"`
			CurrentGradeLevel int    `json:"current_grade_level"`
			Gender            string `json:"gender"`
			EnrollmentStatus  string `json:"enrollment_status"`
		} `json:"student_profile"`
	}
	_ = json.Unmarshal(res.Data, &student)
	fmt.Printf("  -> [PASS] Siswa berhasil dibuat: %s (ID: %s, NISN: %s, Status: %s)\n",
		student.FullName, student.ID, student.StudentProfile.StudentNumber, student.StudentProfile.EnrollmentStatus)

	// GET STUDENT DETAIL
	reqGet, _ := http.NewRequest("GET", baseURL+"/users/"+student.ID, nil)
	reqGet.Header.Set("Authorization", "Bearer "+token)
	respGet, err := http.DefaultClient.Do(reqGet)
	if err != nil || respGet.StatusCode != http.StatusOK {
		fatal("Get student detail error:", err)
	}
	respGet.Body.Close()
	fmt.Println("  -> [PASS] Detail siswa berhasil diambil.")

	// UPDATE STUDENT
	updatePayload, _ := json.Marshal(map[string]interface{}{
		"full_name":           "Budi Pratama Wijaya",
		"status":              "active",
		"student_number":      "0091234567",
		"gender":              "L",
		"current_grade_level": 8,
		"enrollment_status":   "active",
	})
	reqPut, _ := http.NewRequest("PUT", baseURL+"/users/"+student.ID, bytes.NewBuffer(updatePayload))
	reqPut.Header.Set("Content-Type", "application/json")
	reqPut.Header.Set("Authorization", "Bearer "+token)
	respPut, err := http.DefaultClient.Do(reqPut)
	if err != nil || respPut.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(respPut.Body)
		fatal("Update student error:", string(body))
	}
	respPut.Body.Close()
	fmt.Println("  -> [PASS] Data profil siswa berhasil diperbarui.")

	// DELETE STUDENT
	reqDel, _ := http.NewRequest("DELETE", baseURL+"/users/"+student.ID, nil)
	reqDel.Header.Set("Authorization", "Bearer "+token)
	respDel, err := http.DefaultClient.Do(reqDel)
	if err != nil || respDel.StatusCode != http.StatusOK {
		fatal("Delete student error:", err)
	}
	respDel.Body.Close()
	fmt.Println("  -> [PASS] Siswa berhasil dinonaktifkan/dihapus.")
}

func testImportTeacher(token string) {
	fmt.Println("\n--- [4] Menguji Impor CSV Guru ---")

	csvContent := "nama_lengkap,nip,username,email,spesialisasi,nomor_telepon,kata_sandi\r\n" +
		"\"Dra. Sri Wahyuni, M.Pd\",197803152003122002,sri.wahyuni,sri.wahyuni@smp.sch.id,Matematika SMP,081234567888,Guru2026!\r\n"

	// 1. Validasi CSV
	valResp := uploadCSVForValidation(token, "teacher", csvContent)
	var valData struct {
		TotalRows int `json:"total_rows"`
		ValidRows int `json:"valid_rows"`
		Rows      []map[string]interface{} `json:"rows"`
	}
	_ = json.Unmarshal(valResp.Data, &valData)
	if valData.ValidRows != 1 {
		fatal(fmt.Sprintf("Validasi guru gagal: total %d, valid %d", valData.TotalRows, valData.ValidRows))
	}
	fmt.Printf("  -> [PASS] Validasi berkas CSV guru berhasil (Total: %d, Valid: %d)\n", valData.TotalRows, valData.ValidRows)

	// 2. Eksekusi Impor
	execPayload, _ := json.Marshal(map[string]interface{}{
		"role":        "teacher",
		"skip_errors": true,
		"rows":        valData.Rows,
	})

	req, _ := http.NewRequest("POST", baseURL+"/users/import/execute", bytes.NewBuffer(execPayload))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := http.DefaultClient.Do(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		fatal("Execute import teacher error:", string(body))
	}
	defer resp.Body.Close()

	var execRes ApiResponse
	_ = json.NewDecoder(resp.Body).Decode(&execRes)

	var execData struct {
		ImportedCount int `json:"imported_count"`
		FailedCount   int `json:"failed_count"`
	}
	_ = json.Unmarshal(execRes.Data, &execData)
	if execData.ImportedCount != 1 {
		fatal(fmt.Sprintf("Eksekusi import guru gagal: imported %d, failed %d", execData.ImportedCount, execData.FailedCount))
	}
	fmt.Printf("  -> [PASS] Eksekusi impor guru sukses: %d akun berhasil terdaftar!\n", execData.ImportedCount)
}

func testImportStudent(token string) {
	fmt.Println("\n--- [5] Menguji Impor CSV Siswa ---")

	csvContent := "nama_lengkap,nisn,username,tingkat_kelas,rombel,jenis_kelamin,tanggal_lahir,email,nomor_telepon,kata_sandi\r\n" +
		"Farhan Pratama,0099887766,farhan.pratama,7,7A,L,2013-02-15,farhan@siswa.sch.id,081234567999,Siswa2026!\r\n"

	// 1. Validasi CSV
	valResp := uploadCSVForValidation(token, "student", csvContent)
	var valData struct {
		TotalRows int `json:"total_rows"`
		ValidRows int `json:"valid_rows"`
		Rows      []map[string]interface{} `json:"rows"`
	}
	_ = json.Unmarshal(valResp.Data, &valData)
	if valData.ValidRows != 1 {
		fatal(fmt.Sprintf("Validasi siswa gagal: total %d, valid %d", valData.TotalRows, valData.ValidRows))
	}
	fmt.Printf("  -> [PASS] Validasi berkas CSV siswa berhasil (Total: %d, Valid: %d)\n", valData.TotalRows, valData.ValidRows)

	// 2. Eksekusi Impor
	execPayload, _ := json.Marshal(map[string]interface{}{
		"role":        "student",
		"skip_errors": true,
		"rows":        valData.Rows,
	})

	req, _ := http.NewRequest("POST", baseURL+"/users/import/execute", bytes.NewBuffer(execPayload))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := http.DefaultClient.Do(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		fatal("Execute import student error:", string(body))
	}
	defer resp.Body.Close()

	var execRes ApiResponse
	_ = json.NewDecoder(resp.Body).Decode(&execRes)

	var execData struct {
		ImportedCount int `json:"imported_count"`
		FailedCount   int `json:"failed_count"`
	}
	_ = json.Unmarshal(execRes.Data, &execData)
	if execData.ImportedCount != 1 {
		fatal(fmt.Sprintf("Eksekusi import siswa gagal: imported %d, failed %d", execData.ImportedCount, execData.FailedCount))
	}
	fmt.Printf("  -> [PASS] Eksekusi impor siswa sukses: %d akun berhasil terdaftar!\n", execData.ImportedCount)
}

func uploadCSVForValidation(token, role, csvContent string) ApiResponse {
	var b bytes.Buffer
	w := multipart.NewWriter(&b)

	part, err := w.CreateFormFile("file", "import.csv")
	if err != nil {
		fatal("Form file error:", err)
	}
	_, _ = part.Write([]byte(csvContent))
	_ = w.WriteField("role", role)
	w.Close()

	req, _ := http.NewRequest("POST", baseURL+"/users/import/validate", &b)
	req.Header.Set("Content-Type", w.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := http.DefaultClient.Do(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		fatal("Validate import HTTP error:", string(body))
	}
	defer resp.Body.Close()

	var apiResp ApiResponse
	_ = json.NewDecoder(resp.Body).Decode(&apiResp)
	return apiResp
}

func fatal(msg ...interface{}) {
	fmt.Println("\n[FATAL ERROR]:", fmt.Sprint(msg...))
	os.Exit(1)
}
