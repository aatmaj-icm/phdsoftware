package httpapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	"phdsoftware/internal/auth"
	"phdsoftware/internal/config"
	"phdsoftware/internal/service"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"gorm.io/gorm"
)

type API struct {
	db     *gorm.DB
	cfg    config.Config
	svc    *service.Service
	router chi.Router
}

func New(db *gorm.DB, cfg config.Config) http.Handler {
	a := &API{
		db:     db,
		cfg:    cfg,
		svc:    service.New(db, cfg.UploadDir),
		router: chi.NewRouter(),
	}
	a.routes()
	return a.router
}

func (a *API) routes() {
	r := a.router
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://localhost:3000"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: false,
		MaxAge:           300,
	}))
	r.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
	})
	r.Post("/api/auth/login", a.login)

	r.Group(func(r chi.Router) {
		r.Use(auth.Middleware(a.cfg.JWTSecret))
		r.Get("/api/auth/me", a.me)

		r.Get("/api/lookups/faculties", a.lookupFaculties)
		r.Get("/api/lookups/subjects", a.lookupSubjects)
		r.Get("/api/lookups/research-centres", a.lookupCentres)
		r.Get("/api/lookups/guides", a.lookupGuides)
		r.Get("/api/lookups/referees", a.lookupReferees)
		r.Get("/api/lookups/co-guides", a.lookupCoGuides)
		r.Get("/api/lookups/static/{code}", a.lookupStatic)

		r.Get("/api/reports/templates", a.reportTemplates)
		r.With(auth.Require("admin", "data_entry")).Post("/api/reports/generate", a.reportGenerate)

		for _, path := range []string{
			"faculties", "subjects", "research-centres", "fees",
			"guides", "co-guides", "referees", "scholars",
		} {
			a.mount(r, path)
		}
	})
}

func (a *API) mount(r chi.Router, path string) {
	write := auth.Require("admin", "data_entry")
	admin := auth.Require("admin")
	base := "/api/" + path
	r.Get(base, a.list(path))
	r.Get(base+"/export", a.export(path))
	r.With(write).Post(base, a.create(path))
	if path == "research-centres" {
		r.Get(base+"/{id}/subjects", a.centreSubjects)
		r.With(write).Put(base+"/{id}/subjects", a.putCentreSubjects)
	}
	if path == "guides" {
		r.Get(base+"/{id}/subjects", a.guideSubjects)
		r.With(write).Put(base+"/{id}/subjects", a.putGuideSubjects)
	}
	if path == "scholars" {
		r.Get(base+"/{id}/documents", a.listDocs)
		r.With(write).Post(base+"/{id}/documents", a.uploadDoc)
		r.Get(base+"/{id}/documents/{docId}/download", a.downloadDoc)
		r.With(admin).Delete(base+"/{id}/documents/{docId}", a.deleteDoc)
	}
	r.Get(base+"/{id}", a.get(path))
	r.With(write).Put(base+"/{id}", a.update(path))
	r.With(admin).Delete(base+"/{id}", a.remove(path))
}

func (a *API) login(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	if strings.TrimSpace(body.Email) == "" || body.Password == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "email and password are required"})
		return
	}
	token, user, err := auth.Login(a.db, a.cfg.JWTSecret, body.Email, body.Password)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"token": token, "user": user})
}

func (a *API) me(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, auth.Current(r))
}

func (a *API) list(path string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		page, ps, q := pageParams(r)
		out, err := a.svc.List(path, q, page, ps)
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, out)
	}
}

func (a *API) get(path string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := parseID(chi.URLParam(r, "id"))
		if err != nil {
			writeErr(w, err)
			return
		}
		out, err := a.svc.Get(path, id)
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, out)
	}
}

func (a *API) create(path string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := readJSON(r)
		if err != nil {
			writeErr(w, err)
			return
		}
		out, err := a.svc.Create(path, auth.Current(r).ID, body)
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, out)
	}
}

func (a *API) update(path string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := parseID(chi.URLParam(r, "id"))
		if err != nil {
			writeErr(w, err)
			return
		}
		body, err := readJSON(r)
		if err != nil {
			writeErr(w, err)
			return
		}
		out, err := a.svc.Update(path, auth.Current(r).ID, id, body)
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, out)
	}
}

func (a *API) remove(path string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := parseID(chi.URLParam(r, "id"))
		if err != nil {
			writeErr(w, err)
			return
		}
		if err := a.svc.Delete(path, auth.Current(r).ID, id); err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
	}
}

func (a *API) export(path string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, _, q := pageParams(r)
		name, ctype, data, err := a.svc.Export(path, r.URL.Query().Get("format"), q)
		if err != nil {
			writeErr(w, err)
			return
		}
		w.Header().Set("Content-Type", ctype)
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", name))
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(data)
	}
}

func (a *API) lookupFaculties(w http.ResponseWriter, _ *http.Request) {
	out, err := a.svc.LookupFaculties()
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (a *API) lookupSubjects(w http.ResponseWriter, r *http.Request) {
	facultyID, err := queryUint(r, "faculty_id")
	if err != nil {
		writeErr(w, err)
		return
	}
	out, err := a.svc.LookupSubjects(facultyID)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (a *API) lookupCentres(w http.ResponseWriter, r *http.Request) {
	facultyID, err := queryUint(r, "faculty_id")
	if err != nil {
		writeErr(w, err)
		return
	}
	out, err := a.svc.LookupCentres(facultyID)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (a *API) lookupGuides(w http.ResponseWriter, r *http.Request) {
	facultyID, err := queryUint(r, "faculty_id")
	if err != nil {
		writeErr(w, err)
		return
	}
	subjectID, err := queryUint(r, "subject_id")
	if err != nil {
		writeErr(w, err)
		return
	}
	out, err := a.svc.LookupGuides(facultyID, subjectID)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (a *API) lookupReferees(w http.ResponseWriter, r *http.Request) {
	facultyID, err := queryUint(r, "faculty_id")
	if err != nil {
		writeErr(w, err)
		return
	}
	out, err := a.svc.LookupReferees(facultyID)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (a *API) lookupCoGuides(w http.ResponseWriter, _ *http.Request) {
	out, err := a.svc.LookupCoGuides()
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (a *API) lookupStatic(w http.ResponseWriter, r *http.Request) {
	out, err := a.svc.StaticLookup(chi.URLParam(r, "code"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (a *API) subjectIDs(w http.ResponseWriter, r *http.Request, get func(uint) ([]uint, error), put func(uint, uint, []uint) ([]uint, error)) {
	id, err := parseID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	if r.Method == http.MethodGet {
		ids, err := get(id)
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"subject_ids": ids})
		return
	}
	var body struct {
		SubjectIDs []uint `json:"subject_ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	ids, err := put(auth.Current(r).ID, id, body.SubjectIDs)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"subject_ids": ids})
}

func (a *API) centreSubjects(w http.ResponseWriter, r *http.Request) {
	a.subjectIDs(w, r, a.svc.CentreSubjectIDs, a.svc.ReplaceCentreSubjects)
}

func (a *API) putCentreSubjects(w http.ResponseWriter, r *http.Request) {
	a.subjectIDs(w, r, a.svc.CentreSubjectIDs, a.svc.ReplaceCentreSubjects)
}

func (a *API) guideSubjects(w http.ResponseWriter, r *http.Request) {
	a.subjectIDs(w, r, a.svc.GuideSubjectIDs, a.svc.ReplaceGuideSubjects)
}

func (a *API) putGuideSubjects(w http.ResponseWriter, r *http.Request) {
	a.subjectIDs(w, r, a.svc.GuideSubjectIDs, a.svc.ReplaceGuideSubjects)
}

func (a *API) reportTemplates(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"data": service.Templates()})
}

func (a *API) reportGenerate(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Template  string `json:"template"`
		ScholarID uint   `json:"scholar_id"`
		Format    string `json:"format"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	gen, err := a.svc.GenerateReport(body.Template, body.ScholarID, body.Format)
	if err != nil {
		writeErr(w, err)
		return
	}
	w.Header().Set("Content-Type", gen.ContentType)
	if body.Format == "docx" || strings.EqualFold(body.Format, "docx") {
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", gen.Filename))
	}
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(gen.Body)
}

func (a *API) listDocs(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	rows, err := a.svc.ListScholarDocuments(id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": rows})
}

func (a *API) uploadDoc(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 10<<20+4096)
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid multipart upload"})
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "file is required"})
		return
	}
	defer file.Close()
	if header.Size > 10<<20 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "file exceeds 10MB"})
		return
	}
	doc, err := a.svc.UploadScholarDocument(auth.Current(r).ID, id, r.FormValue("category"), header.Filename, file)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, doc)
}

func (a *API) downloadDoc(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	docID, err := parseID(chi.URLParam(r, "docId"))
	if err != nil {
		writeErr(w, err)
		return
	}
	doc, err := a.svc.OpenScholarDocument(id, docID)
	if err != nil {
		writeErr(w, err)
		return
	}
	f, err := os.Open(doc.FilePath)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "document file not found"})
		return
	}
	defer f.Close()
	w.Header().Set("Content-Type", service.ContentTypeFor(doc.FileName))
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", doc.FileName))
	w.WriteHeader(http.StatusOK)
	_, _ = io.Copy(w, f)
}

func (a *API) deleteDoc(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	docID, err := parseID(chi.URLParam(r, "docId"))
	if err != nil {
		writeErr(w, err)
		return
	}
	if err := a.svc.DeleteScholarDocument(auth.Current(r).ID, id, docID); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
