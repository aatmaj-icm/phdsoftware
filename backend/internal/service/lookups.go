package service

import (
	"strings"

	"phdsoftware/internal/models"
)

type Option struct {
	ID    uint   `json:"id"`
	Label string `json:"label"`
}

type StaticOption struct {
	ID        uint   `json:"id"`
	ValueCode string `json:"value_code"`
	Label     string `json:"label"`
}

func (s *Service) LookupFaculties() ([]Option, error) {
	var rows []models.Faculty
	if err := s.DB.Order("description asc, id asc").Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]Option, 0, len(rows))
	for _, r := range rows {
		out = append(out, Option{ID: r.ID, Label: r.Description})
	}
	return out, nil
}

func (s *Service) LookupSubjects(facultyID uint) ([]Option, error) {
	q := s.DB.Model(&models.Subject{}).Order("name asc, id asc")
	if facultyID > 0 {
		q = q.Where("faculty_id = ?", facultyID)
	}
	var rows []models.Subject
	if err := q.Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]Option, 0, len(rows))
	for _, r := range rows {
		out = append(out, Option{ID: r.ID, Label: r.Name})
	}
	return out, nil
}

func (s *Service) LookupCentres(facultyID uint) ([]Option, error) {
	q := s.DB.Model(&models.ResearchCentre{}).Order("name asc, id asc")
	if facultyID > 0 {
		q = q.Where("faculty_id = ?", facultyID)
	}
	var rows []models.ResearchCentre
	if err := q.Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]Option, 0, len(rows))
	for _, r := range rows {
		out = append(out, Option{ID: r.ID, Label: r.Name})
	}
	return out, nil
}

func (s *Service) LookupGuides(facultyID, subjectID uint) ([]Option, error) {
	q := s.DB.Model(&models.Guide{}).Order("name asc, id asc")
	if facultyID > 0 {
		q = q.Where("faculty_id = ?", facultyID)
	}
	if subjectID > 0 {
		q = q.Where("id IN (SELECT guide_id FROM guide_subjects WHERE subject_id = ?)", subjectID)
	}
	var rows []models.Guide
	if err := q.Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]Option, 0, len(rows))
	for _, r := range rows {
		label := strings.TrimSpace(r.Name)
		if label == "" {
			label = personLabel(r.FirstName, r.MiddleName, r.LastName, "")
		}
		if label == "" {
			label = "Guide"
		}
		out = append(out, Option{ID: r.ID, Label: label})
	}
	return out, nil
}

func (s *Service) LookupReferees(facultyID uint) ([]Option, error) {
	q := s.DB.Model(&models.Referee{}).Order("last_name asc, first_name asc, id asc")
	if facultyID > 0 {
		q = q.Where("faculty_id = ?", facultyID)
	}
	var rows []models.Referee
	if err := q.Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]Option, 0, len(rows))
	for _, r := range rows {
		out = append(out, Option{ID: r.ID, Label: personLabel(r.FirstName, r.MiddleName, r.LastName, r.Organisation)})
	}
	return out, nil
}

func (s *Service) LookupCoGuides() ([]Option, error) {
	var rows []models.CoGuide
	if err := s.DB.Order("last_name asc, first_name asc, id asc").Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]Option, 0, len(rows))
	for _, r := range rows {
		out = append(out, Option{ID: r.ID, Label: personLabel(r.FirstName, r.MiddleName, r.LastName, r.Organisation)})
	}
	return out, nil
}

func (s *Service) StaticLookup(code string) ([]StaticOption, error) {
	code = strings.TrimSpace(code)
	var rows []models.LookupValue
	if err := s.DB.Where("lookup_code = ?", code).Order("sort_order asc, id asc").Find(&rows).Error; err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, NotFound("unknown lookup")
	}
	out := make([]StaticOption, 0, len(rows))
	for _, r := range rows {
		out = append(out, StaticOption{ID: r.ID, ValueCode: r.ValueCode, Label: r.Label})
	}
	return out, nil
}

func personLabel(first, middle, last, fallback string) string {
	name := strings.TrimSpace(strings.Join(strings.Fields(first+" "+middle+" "+last), " "))
	if name == "" {
		name = strings.TrimSpace(fallback)
	}
	if name == "" {
		return "Untitled"
	}
	return name
}
