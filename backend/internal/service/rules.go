package service

import (
	"errors"
	"strings"

	"phdsoftware/internal/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func countSQL(db *gorm.DB, query string, args ...any) (int64, error) {
	var n int64
	err := db.Raw(query, args...).Row().Scan(&n)
	return n, err
}

func anyCount(db *gorm.DB, msg string, queries []string, args ...any) error {
	for _, q := range queries {
		n, err := countSQL(db, q, args...)
		if err != nil {
			return err
		}
		if n > 0 {
			return Conflict(msg)
		}
	}
	return nil
}

func requireRow(db *gorm.DB, table string, id uint, field string, required bool) error {
	if id == 0 {
		if required {
			return BadRequest(field + " is required")
		}
		return nil
	}
	n, err := countSQL(db, "SELECT COUNT(*) FROM "+table+" WHERE id = ? AND deleted_at IS NULL", id)
	if err != nil {
		return err
	}
	if n == 0 {
		return BadRequest(field + " not found")
	}
	return nil
}

func requirePtr(db *gorm.DB, table string, id *uint, field string, required bool) error {
	if id == nil || *id == 0 {
		if required {
			return BadRequest(field + " is required")
		}
		return nil
	}
	return requireRow(db, table, *id, field, true)
}

func uniqueWhere(db *gorm.DB, model any, query string, args []any, id uint, msg string) error {
	q := db.Model(model).Where(query, args...)
	if id > 0 {
		q = q.Where("id <> ?", id)
	}
	var n int64
	if err := q.Count(&n).Error; err != nil {
		return err
	}
	if n > 0 {
		return Conflict(msg)
	}
	return nil
}

func requireCode(db *gorm.DB, lookup, value, field string, required bool) error {
	value = strings.TrimSpace(value)
	if value == "" {
		if required {
			return BadRequest(field + " is required")
		}
		return nil
	}
	var n int64
	err := db.Model(&models.LookupValue{}).Where("lookup_code = ? AND value_code = ?", lookup, value).Count(&n).Error
	if err != nil {
		return err
	}
	if n == 0 {
		return BadRequest(field + " is not a valid code")
	}
	return nil
}

func requireText(val, field string) error {
	if strings.TrimSpace(val) == "" {
		return BadRequest(field + " is required")
	}
	return nil
}

func facultyReferenced(db *gorm.DB, id uint) error {
	return anyCount(db, "faculty is referenced by other records", []string{
		"SELECT COUNT(*) FROM subjects WHERE faculty_id = ? AND deleted_at IS NULL",
		"SELECT COUNT(*) FROM research_centres WHERE faculty_id = ? AND deleted_at IS NULL",
		"SELECT COUNT(*) FROM fees WHERE faculty_id = ? AND deleted_at IS NULL",
		"SELECT COUNT(*) FROM guides WHERE faculty_id = ? AND deleted_at IS NULL",
		"SELECT COUNT(*) FROM referees WHERE faculty_id = ? AND deleted_at IS NULL",
		"SELECT COUNT(*) FROM scholars WHERE faculty_id = ? AND deleted_at IS NULL",
	}, id)
}

func subjectReferenced(db *gorm.DB, id uint) error {
	checks := []struct {
		q    string
		args []any
	}{
		{"SELECT COUNT(*) FROM fees WHERE subject_id = ? AND deleted_at IS NULL", []any{id}},
		{`SELECT COUNT(*) FROM research_centre_subjects rcs
		  JOIN research_centres rc ON rc.id = rcs.research_centre_id AND rc.deleted_at IS NULL
		  WHERE rcs.subject_id = ?`, []any{id}},
		{`SELECT COUNT(*) FROM guide_subjects gs
		  JOIN guides g ON g.id = gs.guide_id AND g.deleted_at IS NULL
		  WHERE gs.subject_id = ?`, []any{id}},
		{"SELECT COUNT(*) FROM scholars WHERE subject_id = ? AND deleted_at IS NULL", []any{id}},
	}
	for _, c := range checks {
		n, err := countSQL(db, c.q, c.args...)
		if err != nil {
			return err
		}
		if n > 0 {
			return Conflict("subject is referenced by other records")
		}
	}
	return nil
}

func centreReferenced(db *gorm.DB, id uint) error {
	return anyCount(db, "research centre is referenced by other records", []string{
		"SELECT COUNT(*) FROM guides WHERE research_centre_id = ? AND deleted_at IS NULL",
		"SELECT COUNT(*) FROM scholars WHERE research_centre_id = ? AND deleted_at IS NULL",
	}, id)
}

func guideReferenced(db *gorm.DB, id uint) error {
	return anyCount(db, "guide is referenced by other records", []string{
		"SELECT COUNT(*) FROM scholars WHERE guide_id = ? AND deleted_at IS NULL",
	}, id)
}

func refereeReferenced(db *gorm.DB, id uint) error {
	n, err := countSQL(db, `SELECT COUNT(*) FROM scholars
		WHERE deleted_at IS NULL AND (referee1_id = ? OR referee2_id = ? OR referee3_id = ?)`, id, id, id)
	if err != nil {
		return err
	}
	if n > 0 {
		return Conflict("referee is referenced by other records")
	}
	return nil
}

func validateFaculty(db *gorm.DB, f *models.Faculty) error {
	if err := requireText(f.Description, "description"); err != nil {
		return err
	}
	return uniqueWhere(db, &models.Faculty{}, "description = ?", []any{f.Description}, f.ID, "faculty description already exists")
}

func validateSubject(db *gorm.DB, s *models.Subject) error {
	if err := requireText(s.Name, "name"); err != nil {
		return err
	}
	if err := requireText(s.Code, "code"); err != nil {
		return err
	}
	if err := requireRow(db, "faculties", s.FacultyID, "faculty_id", true); err != nil {
		return err
	}
	return uniqueWhere(db, &models.Subject{}, "code = ?", []any{s.Code}, s.ID, "subject code already exists")
}

func validateCentre(db *gorm.DB, c *models.ResearchCentre) error {
	if err := requireText(c.Name, "name"); err != nil {
		return err
	}
	if err := requireText(c.Code, "code"); err != nil {
		return err
	}
	if err := requireRow(db, "faculties", c.FacultyID, "faculty_id", true); err != nil {
		return err
	}
	return uniqueWhere(db, &models.ResearchCentre{}, "code = ?", []any{c.Code}, c.ID, "research centre code already exists")
}

func validateFees(db *gorm.DB, f *models.Fees) error {
	if err := requireRow(db, "faculties", f.FacultyID, "faculty_id", true); err != nil {
		return err
	}
	if err := requireRow(db, "subjects", f.SubjectID, "subject_id", true); err != nil {
		return err
	}
	if err := requireCode(db, "category", f.CategoryCode, "category_code", true); err != nil {
		return err
	}
	if err := requireCode(db, "fees_status", f.StatusCode, "status_code", false); err != nil {
		return err
	}
	if err := requireCode(db, "fees_status", f.RegistrationStatusCode, "registration_status_code", false); err != nil {
		return err
	}
	return uniqueWhere(db, &models.Fees{}, "faculty_id = ? AND subject_id = ? AND category_code = ?",
		[]any{f.FacultyID, f.SubjectID, f.CategoryCode}, f.ID, "fees combination already exists")
}

func prepareGuide(g *models.Guide) {
	if strings.TrimSpace(g.Name) == "" {
		g.Name = strings.TrimSpace(strings.Join(strings.Fields(g.FirstName+" "+g.MiddleName+" "+g.LastName), " "))
	}
}

func validateGuide(db *gorm.DB, g *models.Guide) error {
	if g.MaxScholars < 0 {
		return BadRequest("max_scholars cannot be negative")
	}
	if err := requireRow(db, "faculties", g.FacultyID, "faculty_id", true); err != nil {
		return err
	}
	if err := requirePtr(db, "research_centres", g.ResearchCentreID, "research_centre_id", false); err != nil {
		return err
	}
	if err := requireCode(db, "gender", g.GenderCode, "gender_code", false); err != nil {
		return err
	}
	if err := requireCode(db, "bank_account_type", g.BankAccountTypeCode, "bank_account_type_code", false); err != nil {
		return err
	}
	return requireCode(db, "guide_barred", g.IsBarredCode, "is_barred_code", false)
}

func validatePerson(db *gorm.DB, p *models.PersonProfile) error {
	if err := requireText(p.Designation, "designation"); err != nil {
		return err
	}
	if err := requireText(p.Organisation, "organisation"); err != nil {
		return err
	}
	if err := requireCode(db, "gender", p.GenderCode, "gender_code", true); err != nil {
		return err
	}
	if err := requireText(p.Phone, "phone"); err != nil {
		return err
	}
	if err := requireText(p.MobileAlt, "mobile_alt"); err != nil {
		return err
	}
	if err := requireText(p.EmailAlt, "email_alt"); err != nil {
		return err
	}
	if err := requireCode(db, "bank_account_type", p.AccountTypeCode, "account_type_code", true); err != nil {
		return err
	}
	if err := requireText(p.BankName, "bank_name"); err != nil {
		return err
	}
	if err := requireText(p.IFSCode, "ifs_code"); err != nil {
		return err
	}
	if err := requireText(p.BranchName, "branch_name"); err != nil {
		return err
	}
	if err := requireText(p.BranchCity, "branch_city"); err != nil {
		return err
	}
	return requireCode(db, "referee_status", p.StatusCode, "status_code", false)
}

func validateCoGuide(db *gorm.DB, c *models.CoGuide) error {
	return validatePerson(db, &c.PersonProfile)
}

func validateReferee(db *gorm.DB, r *models.Referee) error {
	if err := validatePerson(db, &r.PersonProfile); err != nil {
		return err
	}
	return requireRow(db, "faculties", r.FacultyID, "faculty_id", true)
}

func validateScholar(db *gorm.DB, s *models.Scholar) error {
	if err := requireText(s.PRN, "prn"); err != nil {
		return err
	}
	if err := requireText(s.FileNo, "file_no"); err != nil {
		return err
	}
	if err := requirePtr(db, "faculties", s.FacultyID, "faculty_id", false); err != nil {
		return err
	}
	if err := requirePtr(db, "subjects", s.SubjectID, "subject_id", false); err != nil {
		return err
	}
	if err := requirePtr(db, "research_centres", s.ResearchCentreID, "research_centre_id", false); err != nil {
		return err
	}
	if err := requirePtr(db, "guides", s.GuideID, "guide_id", false); err != nil {
		return err
	}
	if err := requirePtr(db, "referees", s.Referee1ID, "referee1_id", false); err != nil {
		return err
	}
	if err := requirePtr(db, "referees", s.Referee2ID, "referee2_id", false); err != nil {
		return err
	}
	if err := requirePtr(db, "referees", s.Referee3ID, "referee3_id", false); err != nil {
		return err
	}
	codes := []struct{ lookup, val, field string }{
		{"gender", s.GenderCode, "gender_code"},
		{"category", s.CategoryCode, "category_code"},
		{"registration_status", s.RegistrationStatusCode, "registration_status_code"},
		{"mode", s.ModeCode, "mode_code"},
		{"eligibility_status", s.EligibilityStatusCode, "eligibility_status_code"},
		{"result_status", s.ResultStatusCode, "result_status_code"},
		{"registration_status", s.StatusCode, "status_code"},
	}
	for _, c := range codes {
		if err := requireCode(db, c.lookup, c.val, c.field, false); err != nil {
			return err
		}
	}
	if err := uniqueWhere(db, &models.Scholar{}, "prn = ?", []any{s.PRN}, s.ID, "scholar prn already exists"); err != nil {
		return err
	}
	return uniqueWhere(db, &models.Scholar{}, "file_no = ?", []any{s.FileNo}, s.ID, "scholar file number already exists")
}

func enforceGuideCap(tx *gorm.DB, guideID *uint, selfID uint) error {
	if guideID == nil || *guideID == 0 {
		return nil
	}
	var g models.Guide
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&g, *guideID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return BadRequest("guide not found")
	}
	if err != nil {
		return err
	}
	if g.MaxScholars <= 0 {
		return nil
	}
	q := tx.Model(&models.Scholar{}).Where("guide_id = ?", *guideID)
	if selfID > 0 {
		q = q.Where("id <> ?", selfID)
	}
	var n int64
	if err := q.Count(&n).Error; err != nil {
		return err
	}
	if n >= int64(g.MaxScholars) {
		return Unprocessable("guide has reached max_scholars")
	}
	return nil
}
