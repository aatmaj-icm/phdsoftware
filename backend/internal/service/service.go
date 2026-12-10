package service

import (
	"phdsoftware/internal/models"

	"gorm.io/gorm"
)

type Service struct {
	DB        *gorm.DB
	UploadDir string
	masters   map[string]master
}

func New(db *gorm.DB, uploadDir string) *Service {
	s := &Service{DB: db, UploadDir: uploadDir, masters: map[string]master{}}
	register(s, Resource[models.Faculty]{
		Path: "faculties", Entity: "faculty",
		SearchCols: []string{"description", "dean_name", "email"},
		Validate:   validateFaculty, Referenced: facultyReferenced,
	})
	register(s, Resource[models.Subject]{
		Path: "subjects", Entity: "subject",
		SearchCols: []string{"name", "code", "description"},
		Preload:    func(db *gorm.DB) *gorm.DB { return db.Preload("Faculty") },
		Validate:   validateSubject, Referenced: subjectReferenced,
	})
	register(s, Resource[models.ResearchCentre]{
		Path: "research-centres", Entity: "research_centre",
		SearchCols: []string{"name", "code", "hoi_name", "description"},
		Preload: func(db *gorm.DB) *gorm.DB {
			return db.Preload("Faculty").Preload("Subjects")
		},
		Validate: validateCentre, Referenced: centreReferenced,
	})
	register(s, Resource[models.Fees]{
		Path: "fees", Entity: "fees",
		SearchCols: []string{"category_code", "status_code"},
		Preload: func(db *gorm.DB) *gorm.DB {
			return db.Preload("Faculty").Preload("Subject")
		},
		Validate: validateFees,
	})
	register(s, Resource[models.Guide]{
		Path: "guides", Entity: "guide",
		SearchCols: []string{"name", "first_name", "last_name", "email", "mobile"},
		Preload: func(db *gorm.DB) *gorm.DB {
			return db.Preload("Faculty").Preload("ResearchCentre").Preload("Subjects")
		},
		Prepare: prepareGuide, Validate: validateGuide, Referenced: guideReferenced,
	})
	register(s, Resource[models.CoGuide]{
		Path: "co-guides", Entity: "co_guide",
		SearchCols: []string{"first_name", "last_name", "email", "organisation", "designation"},
		Validate:   validateCoGuide,
	})
	register(s, Resource[models.Referee]{
		Path: "referees", Entity: "referee",
		SearchCols: []string{"first_name", "last_name", "email", "organisation", "designation"},
		Preload:    func(db *gorm.DB) *gorm.DB { return db.Preload("Faculty") },
		Validate:   validateReferee, Referenced: refereeReferenced,
	})
	register(s, Resource[models.Scholar]{
		Path: "scholars", Entity: "scholar",
		SearchCols: []string{"name", "prn", "file_no", "email", "title_of_thesis"},
		Preload: func(db *gorm.DB) *gorm.DB {
			return db.Preload("Guide").Preload("Faculty").Preload("Subject").Preload("ResearchCentre").
				Preload("Referee1").Preload("Referee2").Preload("Referee3")
		},
		Validate: validateScholar,
		BeforeSave: func(tx *gorm.DB, row *models.Scholar) error {
			return enforceGuideCap(tx, row.GuideID, row.ID)
		},
	})
	return s
}

func register[T any](s *Service, res Resource[T]) {
	s.masters[res.Path] = typed[T]{res: res}
}

func (s *Service) known(path string) (master, error) {
	m, ok := s.masters[path]
	if !ok {
		return nil, NotFound("unknown resource")
	}
	return m, nil
}

func (s *Service) List(path, q string, page, ps int) (any, error) {
	m, err := s.known(path)
	if err != nil {
		return nil, err
	}
	return m.list(s.DB, q, page, ps)
}

func (s *Service) Get(path string, id uint) (any, error) {
	m, err := s.known(path)
	if err != nil {
		return nil, err
	}
	return m.get(s.DB, id)
}

func (s *Service) Create(path string, actor uint, body []byte) (any, error) {
	m, err := s.known(path)
	if err != nil {
		return nil, err
	}
	return m.create(s.DB, actor, body)
}

func (s *Service) Update(path string, actor uint, id uint, body []byte) (any, error) {
	m, err := s.known(path)
	if err != nil {
		return nil, err
	}
	return m.update(s.DB, actor, id, body)
}

func (s *Service) Delete(path string, actor, id uint) error {
	m, err := s.known(path)
	if err != nil {
		return err
	}
	return m.del(s.DB, actor, id)
}

func (s *Service) Export(path, format, q string) (string, string, []byte, error) {
	m, err := s.known(path)
	if err != nil {
		return "", "", nil, err
	}
	return m.export(s.DB, format, q)
}
