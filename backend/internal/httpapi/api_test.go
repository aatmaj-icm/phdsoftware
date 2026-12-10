package httpapi

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"phdsoftware/internal/config"
	"phdsoftware/internal/database"
	"phdsoftware/internal/migrate"
	"phdsoftware/internal/seed"

	"gorm.io/gorm"
)

var gdb *gorm.DB

func TestMain(m *testing.M) {
	cfg := config.FromEnv()
	var err error
	gdb, err = database.Connect(cfg.DatabaseURL)
	if err != nil {
		logFatal("database: " + err.Error())
	}
	if err := migrate.Up(cfg.DatabaseURL); err != nil {
		logFatal("migrate: " + err.Error())
	}
	if err := seed.Run(gdb); err != nil {
		logFatal("seed: " + err.Error())
	}
	os.Exit(m.Run())
}

func logFatal(msg string) {
	os.Stderr.WriteString(msg + "\n")
	os.Exit(1)
}

func reset(t *testing.T) {
	t.Helper()
	err := gdb.Exec(`TRUNCATE TABLE
		documents, audit_logs, scholars, fees, guide_subjects, research_centre_subjects,
		guides, co_guides, referees, subjects, research_centres, faculties
		RESTART IDENTITY CASCADE`).Error
	if err != nil {
		t.Fatalf("truncate: %v", err)
	}
}

func newServer(t *testing.T) *httptest.Server {
	t.Helper()
	return httptest.NewServer(New(gdb, config.FromEnv()))
}

func do(t *testing.T, srv *httptest.Server, method, path, token string, body any) (*http.Response, []byte) {
	t.Helper()
	var rdr io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		rdr = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, srv.URL+path, rdr)
	if err != nil {
		t.Fatal(err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	b, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return res, b
}

func mustStatus(t *testing.T, res *http.Response, body []byte, want int) {
	t.Helper()
	if res.StatusCode != want {
		t.Fatalf("status %d want %d body %s", res.StatusCode, want, body)
	}
}

func login(t *testing.T, srv *httptest.Server, email, password string) string {
	t.Helper()
	res, body := do(t, srv, http.MethodPost, "/api/auth/login", "", map[string]string{
		"email": email, "password": password,
	})
	mustStatus(t, res, body, http.StatusOK)
	var out struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		t.Fatal(err)
	}
	if out.Token == "" {
		t.Fatalf("empty token: %s", body)
	}
	return out.Token
}

func asMap(t *testing.T, body []byte) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(body, &m); err != nil {
		t.Fatalf("json: %v body %s", err, body)
	}
	return m
}

func idOf(t *testing.T, body []byte) uint {
	t.Helper()
	m := asMap(t, body)
	n, ok := m["id"].(float64)
	if !ok || n == 0 {
		t.Fatalf("missing id in %s", body)
	}
	return uint(n)
}

func TestLogin(t *testing.T) {
	reset(t)
	srv := newServer(t)
	defer srv.Close()

	tests := []struct {
		name     string
		email    string
		password string
		want     int
		role     string
	}{
		{name: "admin success", email: "admin@phd.local", password: "Admin@123", want: http.StatusOK, role: "admin"},
		{name: "wrong password", email: "admin@phd.local", password: "wrong-password", want: http.StatusUnauthorized},
		{name: "data entry success", email: "entry@phd.local", password: "Entry@123", want: http.StatusOK, role: "data_entry"},
		{name: "viewer success", email: "viewer@phd.local", password: "Viewer@123", want: http.StatusOK, role: "viewer"},
		{name: "unknown user", email: "nobody@phd.local", password: "Admin@123", want: http.StatusUnauthorized},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			res, body := do(t, srv, http.MethodPost, "/api/auth/login", "", map[string]string{
				"email": tc.email, "password": tc.password,
			})
			mustStatus(t, res, body, tc.want)
			if tc.want != http.StatusOK {
				if !strings.Contains(string(body), "error") {
					t.Fatalf("expected error json %s", body)
				}
				return
			}
			var out struct {
				Token string `json:"token"`
				User  struct {
					Email string `json:"email"`
					Role  string `json:"role"`
					Name  string `json:"name"`
				} `json:"user"`
			}
			if err := json.Unmarshal(body, &out); err != nil {
				t.Fatal(err)
			}
			if out.Token == "" || out.User.Role != tc.role || out.User.Email != tc.email {
				t.Fatalf("unexpected login payload %s", body)
			}
		})
	}

	res, body := do(t, srv, http.MethodGet, "/api/auth/me", "", nil)
	mustStatus(t, res, body, http.StatusUnauthorized)

	token := login(t, srv, "viewer@phd.local", "Viewer@123")
	res, body = do(t, srv, http.MethodGet, "/api/auth/me", token, nil)
	mustStatus(t, res, body, http.StatusOK)
	if !strings.Contains(string(body), "viewer@phd.local") {
		t.Fatalf("me payload %s", body)
	}
}

func TestFacultyRolesAndSoftDelete(t *testing.T) {
	reset(t)
	srv := newServer(t)
	defer srv.Close()
	viewer := login(t, srv, "viewer@phd.local", "Viewer@123")
	entry := login(t, srv, "entry@phd.local", "Entry@123")
	admin := login(t, srv, "admin@phd.local", "Admin@123")

	res, body := do(t, srv, http.MethodPost, "/api/faculties", viewer, map[string]string{"description": "Blocked"})
	mustStatus(t, res, body, http.StatusForbidden)

	res, body = do(t, srv, http.MethodPost, "/api/faculties", entry, map[string]string{
		"description": "Role Faculty", "dean_name": "Ada",
	})
	mustStatus(t, res, body, http.StatusCreated)
	id := idOf(t, body)

	res, body = do(t, srv, http.MethodPut, "/api/faculties/"+u(id), entry, map[string]string{
		"description": "Role Faculty", "dean_name": "",
	})
	mustStatus(t, res, body, http.StatusOK)
	if asMap(t, body)["dean_name"] != "" {
		t.Fatalf("dean_name was not cleared: %s", body)
	}

	res, body = do(t, srv, http.MethodDelete, "/api/faculties/"+u(id), viewer, nil)
	mustStatus(t, res, body, http.StatusForbidden)

	res, body = do(t, srv, http.MethodGet, "/api/faculties/"+u(id), viewer, nil)
	mustStatus(t, res, body, http.StatusOK)

	res, body = do(t, srv, http.MethodDelete, "/api/faculties/"+u(id), admin, nil)
	mustStatus(t, res, body, http.StatusOK)

	res, body = do(t, srv, http.MethodGet, "/api/faculties/"+u(id), admin, nil)
	mustStatus(t, res, body, http.StatusNotFound)

	var deletedAt *string
	if err := gdb.Raw("SELECT deleted_at::text FROM faculties WHERE id = ?", id).Scan(&deletedAt).Error; err != nil {
		t.Fatal(err)
	}
	if deletedAt == nil || *deletedAt == "" {
		t.Fatal("expected soft delete")
	}
	var audits int64
	if err := gdb.Table("audit_logs").Where("entity = ? AND action = ? AND entity_id = ?", "faculty", "delete", id).Count(&audits).Error; err != nil {
		t.Fatal(err)
	}
	if audits == 0 {
		t.Fatal("expected delete audit row")
	}
}

func TestCannotDeleteReferencedFaculty(t *testing.T) {
	reset(t)
	srv := newServer(t)
	defer srv.Close()
	admin := login(t, srv, "admin@phd.local", "Admin@123")

	res, body := do(t, srv, http.MethodPost, "/api/faculties", admin, map[string]string{"description": "Science"})
	mustStatus(t, res, body, http.StatusCreated)
	facultyID := idOf(t, body)

	res, body = do(t, srv, http.MethodPost, "/api/subjects", admin, map[string]any{
		"name": "Physics", "code": "PHY", "faculty_id": facultyID,
	})
	mustStatus(t, res, body, http.StatusCreated)
	subjectID := idOf(t, body)

	res, body = do(t, srv, http.MethodDelete, "/api/faculties/"+u(facultyID), admin, nil)
	mustStatus(t, res, body, http.StatusConflict)

	res, body = do(t, srv, http.MethodDelete, "/api/subjects/"+u(subjectID), admin, nil)
	mustStatus(t, res, body, http.StatusOK)

	res, body = do(t, srv, http.MethodDelete, "/api/faculties/"+u(facultyID), admin, nil)
	mustStatus(t, res, body, http.StatusOK)
}

func TestSubjectCodeUnique(t *testing.T) {
	reset(t)
	srv := newServer(t)
	defer srv.Close()
	admin := login(t, srv, "admin@phd.local", "Admin@123")
	res, body := do(t, srv, http.MethodPost, "/api/faculties", admin, map[string]string{"description": "Arts"})
	mustStatus(t, res, body, http.StatusCreated)
	facultyID := idOf(t, body)

	res, body = do(t, srv, http.MethodPost, "/api/subjects", admin, map[string]any{
		"name": "History", "code": "HIST", "faculty_id": facultyID,
	})
	mustStatus(t, res, body, http.StatusCreated)

	res, body = do(t, srv, http.MethodPost, "/api/subjects", admin, map[string]any{
		"name": "History 2", "code": "HIST", "faculty_id": facultyID,
	})
	mustStatus(t, res, body, http.StatusConflict)
	if !strings.Contains(strings.ToLower(string(body)), "code") {
		t.Fatalf("expected code conflict message %s", body)
	}
}

func TestResearchCentreSubjectExclusivity(t *testing.T) {
	reset(t)
	srv := newServer(t)
	defer srv.Close()
	admin := login(t, srv, "admin@phd.local", "Admin@123")
	res, body := do(t, srv, http.MethodPost, "/api/faculties", admin, map[string]string{"description": "Centres"})
	mustStatus(t, res, body, http.StatusCreated)
	facultyID := idOf(t, body)
	res, body = do(t, srv, http.MethodPost, "/api/subjects", admin, map[string]any{
		"name": "Chemistry", "code": "CHEM", "faculty_id": facultyID,
	})
	mustStatus(t, res, body, http.StatusCreated)
	subjectID := idOf(t, body)

	res, body = do(t, srv, http.MethodPost, "/api/research-centres", admin, map[string]any{
		"name": "Centre A", "code": "CA", "faculty_id": facultyID,
	})
	mustStatus(t, res, body, http.StatusCreated)
	centreA := idOf(t, body)
	res, body = do(t, srv, http.MethodPost, "/api/research-centres", admin, map[string]any{
		"name": "Centre B", "code": "CB", "faculty_id": facultyID,
	})
	mustStatus(t, res, body, http.StatusCreated)
	centreB := idOf(t, body)

	res, body = do(t, srv, http.MethodPut, "/api/research-centres/"+u(centreA)+"/subjects", admin, map[string]any{
		"subject_ids": []uint{subjectID},
	})
	mustStatus(t, res, body, http.StatusOK)

	res, body = do(t, srv, http.MethodPut, "/api/research-centres/"+u(centreB)+"/subjects", admin, map[string]any{
		"subject_ids": []uint{subjectID},
	})
	mustStatus(t, res, body, http.StatusConflict)
	if !strings.Contains(strings.ToLower(string(body)), "subject") {
		t.Fatalf("expected subject conflict %s", body)
	}

	res, body = do(t, srv, http.MethodGet, "/api/research-centres/"+u(centreA), admin, nil)
	mustStatus(t, res, body, http.StatusOK)
	if !strings.Contains(string(body), "Chemistry") {
		t.Fatalf("expected preloaded subject %s", body)
	}
}

func TestScholarPRNAndGuideCap(t *testing.T) {
	reset(t)
	srv := newServer(t)
	defer srv.Close()
	admin := login(t, srv, "admin@phd.local", "Admin@123")
	res, body := do(t, srv, http.MethodPost, "/api/faculties", admin, map[string]string{"description": "Guides"})
	mustStatus(t, res, body, http.StatusCreated)
	facultyID := idOf(t, body)
	res, body = do(t, srv, http.MethodPost, "/api/guides", admin, map[string]any{
		"faculty_id": facultyID, "first_name": "Grace", "last_name": "Hopper", "max_scholars": 1,
	})
	mustStatus(t, res, body, http.StatusCreated)
	guideID := idOf(t, body)
	if asMap(t, body)["name"] != "Grace Hopper" {
		t.Fatalf("expected derived guide name %s", body)
	}

	res, body = do(t, srv, http.MethodPost, "/api/scholars", admin, map[string]any{
		"prn": "PRN1", "file_no": "FN1", "guide_id": guideID, "name": "Ada Scholar",
	})
	mustStatus(t, res, body, http.StatusCreated)

	res, body = do(t, srv, http.MethodPost, "/api/scholars", admin, map[string]any{
		"prn": "PRN2", "file_no": "FN2", "guide_id": guideID, "name": "Second",
	})
	mustStatus(t, res, body, http.StatusUnprocessableEntity)
	if !strings.Contains(string(body), "max_scholars") {
		t.Fatalf("expected max_scholars error %s", body)
	}

	res, body = do(t, srv, http.MethodPost, "/api/scholars", admin, map[string]any{
		"prn": "PRN1", "file_no": "FN9", "name": "Duplicate PRN",
	})
	mustStatus(t, res, body, http.StatusConflict)
	if !strings.Contains(strings.ToLower(string(body)), "prn") {
		t.Fatalf("expected prn conflict %s", body)
	}
}

func TestExportCSV(t *testing.T) {
	reset(t)
	srv := newServer(t)
	defer srv.Close()
	admin := login(t, srv, "admin@phd.local", "Admin@123")
	res, body := do(t, srv, http.MethodPost, "/api/faculties", admin, map[string]string{"description": "Quantum Faculty"})
	mustStatus(t, res, body, http.StatusCreated)

	res, body = do(t, srv, http.MethodGet, "/api/faculties/export?format=csv", admin, nil)
	mustStatus(t, res, body, http.StatusOK)
	if !strings.Contains(res.Header.Get("Content-Type"), "text/csv") {
		t.Fatalf("content type %s", res.Header.Get("Content-Type"))
	}
	text := string(body)
	if !strings.Contains(text, "description") || !strings.Contains(text, "Quantum Faculty") {
		t.Fatalf("csv missing header or description:\n%s", text)
	}
}

func TestStaticLookupGender(t *testing.T) {
	reset(t)
	srv := newServer(t)
	defer srv.Close()
	viewer := login(t, srv, "viewer@phd.local", "Viewer@123")
	res, body := do(t, srv, http.MethodGet, "/api/lookups/static/gender", viewer, nil)
	mustStatus(t, res, body, http.StatusOK)
	var rows []struct {
		ValueCode string `json:"value_code"`
		Label     string `json:"label"`
	}
	if err := json.Unmarshal(body, &rows); err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, row := range rows {
		got[row.ValueCode] = true
		if row.Label == "" {
			t.Fatal("empty label")
		}
	}
	for _, code := range []string{"male", "female", "other"} {
		if !got[code] {
			t.Fatalf("missing %s in %s", code, body)
		}
	}
}

func TestReportsAndDocuments(t *testing.T) {
	reset(t)
	dir := t.TempDir()
	t.Setenv("UPLOAD_DIR", dir)
	srv := newServer(t)
	defer srv.Close()
	viewer := login(t, srv, "viewer@phd.local", "Viewer@123")
	entry := login(t, srv, "entry@phd.local", "Entry@123")
	admin := login(t, srv, "admin@phd.local", "Admin@123")

	res, body := do(t, srv, http.MethodGet, "/api/reports/templates", viewer, nil)
	mustStatus(t, res, body, http.StatusOK)
	for _, code := range []string{"admission_letter", "thesis_communication", "viva_notice", "award_notification"} {
		if !strings.Contains(string(body), code) {
			t.Fatalf("missing template %s in %s", code, body)
		}
	}

	res, body = do(t, srv, http.MethodPost, "/api/faculties", entry, map[string]string{"description": "Letters"})
	mustStatus(t, res, body, http.StatusCreated)
	facultyID := idOf(t, body)
	res, body = do(t, srv, http.MethodPost, "/api/subjects", entry, map[string]any{
		"name": "Letters", "code": "LET", "faculty_id": facultyID,
	})
	mustStatus(t, res, body, http.StatusCreated)
	subjectID := idOf(t, body)
	res, body = do(t, srv, http.MethodPost, "/api/research-centres", entry, map[string]any{
		"name": "Letter Centre", "code": "LC", "faculty_id": facultyID,
	})
	mustStatus(t, res, body, http.StatusCreated)
	centreID := idOf(t, body)
	res, body = do(t, srv, http.MethodPost, "/api/guides", entry, map[string]any{
		"faculty_id": facultyID, "name": "Guide Prime", "max_scholars": 0,
	})
	mustStatus(t, res, body, http.StatusCreated)
	guideID := idOf(t, body)
	res, body = do(t, srv, http.MethodPost, "/api/scholars", entry, map[string]any{
		"prn": "DOC1", "file_no": "D1", "name": "Report Scholar", "title_of_thesis": "On Registries",
		"faculty_id": facultyID, "subject_id": subjectID, "research_centre_id": centreID, "guide_id": guideID,
	})
	mustStatus(t, res, body, http.StatusCreated)
	scholarID := idOf(t, body)

	res, body = do(t, srv, http.MethodPost, "/api/reports/generate", viewer, map[string]any{
		"template": "admission_letter", "scholar_id": scholarID, "format": "html",
	})
	mustStatus(t, res, body, http.StatusForbidden)

	res, body = do(t, srv, http.MethodPost, "/api/reports/generate", entry, map[string]any{
		"template": "admission_letter", "scholar_id": scholarID, "format": "html",
	})
	mustStatus(t, res, body, http.StatusOK)
	if !strings.Contains(res.Header.Get("Content-Type"), "text/html") {
		t.Fatalf("html content type %s", res.Header.Get("Content-Type"))
	}
	html := string(body)
	for _, bit := range []string{"Report Scholar", "DOC1", "Guide Prime", "Letters", "Letter Centre", "On Registries"} {
		if !strings.Contains(html, bit) {
			t.Fatalf("html missing %s:\n%s", bit, html)
		}
	}

	res, body = do(t, srv, http.MethodPost, "/api/reports/generate", entry, map[string]any{
		"template": "viva_notice", "scholar_id": scholarID, "format": "docx",
	})
	mustStatus(t, res, body, http.StatusOK)
	if !bytes.HasPrefix(body, []byte("PK")) {
		t.Fatal("docx is not a zip")
	}
	zr, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		t.Fatal(err)
	}
	var docXML string
	for _, f := range zr.File {
		if f.Name == "word/document.xml" {
			rc, err := f.Open()
			if err != nil {
				t.Fatal(err)
			}
			b, _ := io.ReadAll(rc)
			rc.Close()
			docXML = string(b)
		}
	}
	if !strings.Contains(docXML, "Report Scholar") || !strings.Contains(docXML, "On Registries") {
		t.Fatalf("docx xml %s", docXML)
	}

	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	if err := mw.WriteField("category", "identity"); err != nil {
		t.Fatal(err)
	}
	part, err := mw.CreateFormFile("file", "note.pdf")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write([]byte("%PDF-1.4 tiny")); err != nil {
		t.Fatal(err)
	}
	mw.Close()
	req, err := http.NewRequest(http.MethodPost, srv.URL+"/api/scholars/"+u(scholarID)+"/documents", &buf)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+entry)
	up, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	upBody, _ := io.ReadAll(up.Body)
	up.Body.Close()
	mustStatus(t, up, upBody, http.StatusCreated)
	doc := asMap(t, upBody)
	docID := uint(doc["id"].(float64))
	stored, _ := doc["file_path"].(string)
	if stored == "" || !strings.HasPrefix(filepath.Clean(stored), filepath.Clean(dir)) {
		t.Fatalf("stored path %s", stored)
	}

	res, body = do(t, srv, http.MethodGet, "/api/scholars/"+u(scholarID)+"/documents", viewer, nil)
	mustStatus(t, res, body, http.StatusOK)
	if !strings.Contains(string(body), "note.pdf") {
		t.Fatalf("list %s", body)
	}

	res, body = do(t, srv, http.MethodGet, "/api/scholars/"+u(scholarID)+"/documents/"+u(docID)+"/download", viewer, nil)
	mustStatus(t, res, body, http.StatusOK)
	if !bytes.Contains(body, []byte("%PDF-1.4")) {
		t.Fatalf("download %s", body)
	}

	res, body = do(t, srv, http.MethodDelete, "/api/scholars/"+u(scholarID)+"/documents/"+u(docID), entry, nil)
	mustStatus(t, res, body, http.StatusForbidden)
	res, body = do(t, srv, http.MethodDelete, "/api/scholars/"+u(scholarID)+"/documents/"+u(docID), admin, nil)
	mustStatus(t, res, body, http.StatusOK)
	if _, err := os.Stat(stored); err != nil {
		t.Fatalf("file should remain after soft delete: %v", err)
	}
	res, body = do(t, srv, http.MethodGet, "/api/scholars/"+u(scholarID)+"/documents", viewer, nil)
	mustStatus(t, res, body, http.StatusOK)
	if strings.Contains(string(body), "note.pdf") {
		t.Fatalf("deleted doc still listed %s", body)
	}
}

func u(id uint) string {
	return strconvUint(id)
}

func strconvUint(id uint) string {
	return strings.TrimPrefix(strings.Replace(jsonNumber(id), "", "", 1), "")
}

func jsonNumber(id uint) string {
	b, _ := json.Marshal(id)
	return string(b)
}
