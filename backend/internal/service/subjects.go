package service

import (
	"errors"

	"phdsoftware/internal/audit"
	"phdsoftware/internal/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type SubjectIDs struct {
	SubjectIDs []uint `json:"subject_ids"`
}

func (s *Service) CentreSubjectIDs(id uint) ([]uint, error) {
	if err := s.ensure(&models.ResearchCentre{}, id, "research centre not found"); err != nil {
		return nil, err
	}
	return s.subjectIDs("research_centre_subjects", "research_centre_id", id)
}

func (s *Service) GuideSubjectIDs(id uint) ([]uint, error) {
	if err := s.ensure(&models.Guide{}, id, "guide not found"); err != nil {
		return nil, err
	}
	return s.subjectIDs("guide_subjects", "guide_id", id)
}

func (s *Service) ReplaceCentreSubjects(actor, centreID uint, ids []uint) ([]uint, error) {
	ids = uniqueUints(ids)
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		var centre models.ResearchCentre
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&centre, centreID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return NotFound("research centre not found")
			}
			return err
		}
		for _, sid := range ids {
			if err := lockSubject(tx, sid); err != nil {
				return err
			}
			n, err := countSQL(tx, `SELECT COUNT(*) FROM research_centre_subjects rcs
				JOIN research_centres rc ON rc.id = rcs.research_centre_id AND rc.deleted_at IS NULL
				WHERE rcs.subject_id = ? AND rc.id <> ?`, sid, centreID)
			if err != nil {
				return err
			}
			if n > 0 {
				return Conflict("subject is already assigned to another research centre")
			}
		}
		if err := tx.Exec("DELETE FROM research_centre_subjects WHERE research_centre_id = ?", centreID).Error; err != nil {
			return err
		}
		for _, sid := range ids {
			if err := tx.Create(&models.ResearchCentreSubject{ResearchCentreID: centreID, SubjectID: sid}).Error; err != nil {
				return mapDB(err)
			}
		}
		return audit.Write(tx, actor, "update", "research_centre_subjects", centreID, nil, SubjectIDs{SubjectIDs: ids})
	})
	if err != nil {
		return nil, err
	}
	return ids, nil
}

func (s *Service) ReplaceGuideSubjects(actor, guideID uint, ids []uint) ([]uint, error) {
	ids = uniqueUints(ids)
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		var guide models.Guide
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&guide, guideID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return NotFound("guide not found")
			}
			return err
		}
		for _, sid := range ids {
			if err := lockSubject(tx, sid); err != nil {
				return err
			}
		}
		if err := tx.Exec("DELETE FROM guide_subjects WHERE guide_id = ?", guideID).Error; err != nil {
			return err
		}
		for _, sid := range ids {
			if err := tx.Create(&models.GuideSubject{GuideID: guideID, SubjectID: sid}).Error; err != nil {
				return mapDB(err)
			}
		}
		return audit.Write(tx, actor, "update", "guide_subjects", guideID, nil, SubjectIDs{SubjectIDs: ids})
	})
	if err != nil {
		return nil, err
	}
	return ids, nil
}

func (s *Service) ensure(model any, id uint, msg string) error {
	err := s.DB.First(model, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return NotFound(msg)
	}
	return err
}

func (s *Service) subjectIDs(table, col string, id uint) ([]uint, error) {
	var ids []uint
	err := s.DB.Table(table).Where(col+" = ?", id).Order("subject_id asc").Pluck("subject_id", &ids).Error
	if err != nil {
		return nil, err
	}
	if ids == nil {
		ids = []uint{}
	}
	return ids, nil
}

func lockSubject(tx *gorm.DB, id uint) error {
	var sub models.Subject
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&sub, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return BadRequest("subject not found")
	}
	return err
}

func uniqueUints(in []uint) []uint {
	seen := map[uint]bool{}
	out := make([]uint, 0, len(in))
	for _, id := range in {
		if id == 0 || seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	return out
}
