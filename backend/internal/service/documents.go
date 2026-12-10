package service

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode"

	"phdsoftware/internal/audit"
	"phdsoftware/internal/models"

	"gorm.io/gorm"
)

const maxUpload = 10 << 20

var allowedExt = map[string]bool{
	".pdf": true, ".png": true, ".jpg": true, ".jpeg": true, ".docx": true,
}

func (s *Service) ListScholarDocuments(scholarID uint) ([]models.Document, error) {
	if err := s.ensure(&models.Scholar{}, scholarID, "scholar not found"); err != nil {
		return nil, err
	}
	var rows []models.Document
	err := s.DB.Where("master_type = ? AND master_id = ?", "scholar", scholarID).Order("id desc").Find(&rows).Error
	if err != nil {
		return nil, err
	}
	if rows == nil {
		rows = []models.Document{}
	}
	return rows, nil
}

func (s *Service) UploadScholarDocument(actor, scholarID uint, category, filename string, src io.Reader) (*models.Document, error) {
	if err := s.ensure(&models.Scholar{}, scholarID, "scholar not found"); err != nil {
		return nil, err
	}
	category = strings.TrimSpace(category)
	if category == "" {
		return nil, BadRequest("category is required")
	}
	if len(category) > 100 {
		return nil, BadRequest("category exceeds 100 characters")
	}
	ext := strings.ToLower(filepath.Ext(filename))
	if !allowedExt[ext] {
		return nil, BadRequest("file type must be pdf, png, jpeg, or docx")
	}
	safe := sanitizeName(filepath.Base(filename))
	if safe == "" || safe == "." {
		safe = "upload" + ext
	}
	dir := filepath.Join(s.UploadDir, "scholars", strconv.FormatUint(uint64(scholarID), 10))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	id, err := randomID()
	if err != nil {
		return nil, err
	}
	destPath := filepath.Join(dir, id+"_"+safe)
	dst, err := os.Create(destPath)
	if err != nil {
		return nil, err
	}
	n, copyErr := io.Copy(dst, io.LimitReader(src, maxUpload+1))
	closeErr := dst.Close()
	if copyErr != nil {
		os.Remove(destPath)
		return nil, copyErr
	}
	if closeErr != nil {
		os.Remove(destPath)
		return nil, closeErr
	}
	if n > maxUpload {
		os.Remove(destPath)
		return nil, BadRequest("file exceeds 10MB")
	}
	if n == 0 {
		os.Remove(destPath)
		return nil, BadRequest("file is empty")
	}
	doc := &models.Document{
		MasterType: "scholar",
		MasterID:   scholarID,
		Category:   category,
		FileName:   safe,
		FilePath:   destPath,
		UploadedAt: time.Now().UTC(),
	}
	if actor > 0 {
		doc.UploadedBy = &actor
	}
	err = s.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(doc).Error; err != nil {
			return err
		}
		return audit.Write(tx, actor, "create", "document", doc.ID, nil, doc)
	})
	if err != nil {
		os.Remove(destPath)
		return nil, err
	}
	return doc, nil
}

func (s *Service) OpenScholarDocument(scholarID, docID uint) (*models.Document, error) {
	if err := s.ensure(&models.Scholar{}, scholarID, "scholar not found"); err != nil {
		return nil, err
	}
	var doc models.Document
	err := s.DB.Where("id = ? AND master_type = ? AND master_id = ?", docID, "scholar", scholarID).First(&doc).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, NotFound("document not found")
	}
	if err != nil {
		return nil, err
	}
	if err := s.pathInsideUpload(doc.FilePath); err != nil {
		return nil, err
	}
	if _, err := os.Stat(doc.FilePath); err != nil {
		return nil, NotFound("document file not found")
	}
	return &doc, nil
}

func (s *Service) DeleteScholarDocument(actor, scholarID, docID uint) error {
	if err := s.ensure(&models.Scholar{}, scholarID, "scholar not found"); err != nil {
		return err
	}
	return s.DB.Transaction(func(tx *gorm.DB) error {
		var doc models.Document
		err := tx.Where("id = ? AND master_type = ? AND master_id = ?", docID, "scholar", scholarID).First(&doc).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return NotFound("document not found")
		}
		if err != nil {
			return err
		}
		if err := tx.Model(&doc).Update("deleted_by", actor).Error; err != nil {
			return err
		}
		if err := tx.Delete(&doc).Error; err != nil {
			return err
		}
		return audit.Write(tx, actor, "delete", "document", doc.ID, doc, nil)
	})
}

func (s *Service) pathInsideUpload(path string) error {
	root, err := filepath.Abs(s.UploadDir)
	if err != nil {
		return err
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	rel, err := filepath.Rel(root, abs)
	if err != nil || strings.HasPrefix(rel, "..") {
		return BadRequest("invalid file path")
	}
	return nil
}

func sanitizeName(name string) string {
	name = strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '.' || r == '-' || r == '_' {
			return r
		}
		return '_'
	}, name)
	return strings.Trim(name, "._")
}

func randomID() (string, error) {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func ContentTypeFor(name string) string {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".pdf":
		return "application/pdf"
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".docx":
		return "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	default:
		return "application/octet-stream"
	}
}
