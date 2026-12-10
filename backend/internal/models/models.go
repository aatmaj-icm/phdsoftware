package models

import (
	"time"

	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// Base mirrors gorm.Model (id, created_at, updated_at, deleted_at) plus DeletedBy.
// JSON uses snake_case column names. DeletedAt is omitted from API payloads.
type Base struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
	DeletedBy *uint          `json:"deleted_by,omitempty"`
}

type User struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	Email        string    `gorm:"size:150;not null" json:"email"`
	PasswordHash string    `gorm:"size:255;not null" json:"-"`
	Role         string    `gorm:"size:30;not null" json:"role"`
	Name         string    `gorm:"size:150;not null" json:"name"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type PublicUser struct {
	ID    uint   `json:"id"`
	Email string `json:"email"`
	Role  string `json:"role"`
	Name  string `json:"name"`
}

func (u User) Public() PublicUser {
	return PublicUser{ID: u.ID, Email: u.Email, Role: u.Role, Name: u.Name}
}

type LookupValue struct {
	ID         uint   `gorm:"primaryKey" json:"id"`
	LookupCode string `gorm:"size:50;not null" json:"lookup_code"`
	ValueCode  string `gorm:"size:50;not null" json:"value_code"`
	Label      string `gorm:"size:100;not null" json:"label"`
	SortOrder  int    `json:"sort_order"`
}

type AuditLog struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	ActorID   *uint          `json:"actor_id"`
	Action    string         `gorm:"size:20;not null" json:"action"`
	Entity    string         `gorm:"size:80;not null" json:"entity"`
	EntityID  uint           `json:"entity_id"`
	Before    datatypes.JSON `gorm:"type:jsonb" json:"before,omitempty"`
	After     datatypes.JSON `gorm:"type:jsonb" json:"after,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
}

type Document struct {
	ID         uint           `gorm:"primaryKey" json:"id"`
	MasterType string         `gorm:"size:50;not null" json:"master_type"`
	MasterID   uint           `json:"master_id"`
	Category   string         `gorm:"size:100;not null" json:"category"`
	FileName   string         `gorm:"size:255;not null" json:"file_name"`
	FilePath   string         `gorm:"size:500;not null" json:"file_path"`
	UploadedBy *uint          `json:"uploaded_by"`
	UploadedAt time.Time      `json:"uploaded_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`
	DeletedBy  *uint          `json:"deleted_by,omitempty"`
}

type Faculty struct {
	Base
	Description     string `gorm:"size:150;not null" json:"description"`
	DeanName        string `gorm:"size:75;not null;default:''" json:"dean_name"`
	RecognitionDate *Date  `json:"recognition_date"`
	Mobile          string `gorm:"size:15;not null;default:''" json:"mobile"`
	Email           string `gorm:"size:150;not null;default:''" json:"email"`
	AddressLine1    string `gorm:"size:100;not null;default:''" json:"address_line1"`
	AddressLine2    string `gorm:"size:100;not null;default:''" json:"address_line2"`
	AddressLine3    string `gorm:"size:100;not null;default:''" json:"address_line3"`
}

type Subject struct {
	Base
	Name            string   `gorm:"size:100;not null" json:"name"`
	FacultyID       uint     `json:"faculty_id"`
	RecognitionYear *Date    `json:"recognition_year"`
	Code            string   `gorm:"size:50;not null" json:"code"`
	Description     string   `gorm:"size:150;not null;default:''" json:"description"`
	Faculty         *Faculty `gorm:"foreignKey:FacultyID" json:"faculty,omitempty"`
}

type ResearchCentre struct {
	Base
	Name         string    `gorm:"size:100;not null" json:"name"`
	Code         string    `gorm:"size:50;not null" json:"code"`
	HoiName      string    `gorm:"size:100;not null;default:''" json:"hoi_name"`
	AddressLine1 string    `gorm:"size:100;not null;default:''" json:"address_line1"`
	AddressLine2 string    `gorm:"size:100;not null;default:''" json:"address_line2"`
	AddressLine3 string    `gorm:"size:100;not null;default:''" json:"address_line3"`
	FacultyID    uint      `json:"faculty_id"`
	Description  string    `gorm:"size:150;not null;default:''" json:"description"`
	Faculty      *Faculty  `gorm:"foreignKey:FacultyID" json:"faculty,omitempty"`
	Subjects     []Subject `gorm:"many2many:research_centre_subjects" json:"subjects,omitempty"`
}

func (ResearchCentre) TableName() string { return "research_centres" }

type ResearchCentreSubject struct {
	ResearchCentreID uint `gorm:"primaryKey"`
	SubjectID        uint `gorm:"primaryKey"`
}

func (ResearchCentreSubject) TableName() string { return "research_centre_subjects" }

type Fees struct {
	Base
	FacultyID              uint     `json:"faculty_id"`
	SubjectID              uint     `json:"subject_id"`
	CategoryCode           string   `gorm:"size:50;not null" json:"category_code"`
	TuitionFee             *float64 `json:"tuition_fee"`
	EligibilityFee         *float64 `json:"eligibility_fee"`
	StatusCode             string   `gorm:"size:50;not null;default:''" json:"status_code"`
	EnglishProficiencyFee  *float64 `json:"english_proficiency_fee"`
	MedicalInsuranceFee    *float64 `json:"medical_insurance_fee"`
	RegistrationFee        *float64 `json:"registration_fee"`
	RegistrationStatusCode string   `gorm:"size:50;not null;default:''" json:"registration_status_code"`
	Faculty                *Faculty `gorm:"foreignKey:FacultyID" json:"faculty,omitempty"`
	Subject                *Subject `gorm:"foreignKey:SubjectID" json:"subject,omitempty"`
}

func (Fees) TableName() string { return "fees" }

type Guide struct {
	Base
	LastName            string          `gorm:"size:100;not null;default:''" json:"last_name"`
	FirstName           string          `gorm:"size:100;not null;default:''" json:"first_name"`
	MiddleName          string          `gorm:"size:100;not null;default:''" json:"middle_name"`
	Name                string          `gorm:"size:150;not null;default:''" json:"name"`
	Mobile              string          `gorm:"size:15;not null;default:''" json:"mobile"`
	Email               string          `gorm:"size:100;not null;default:''" json:"email"`
	Address1            string          `gorm:"size:100;not null;default:''" json:"address1"`
	Phone               string          `gorm:"size:15;not null;default:''" json:"phone"`
	Address2            string          `gorm:"size:100;not null;default:''" json:"address2"`
	CollegeAddress      string          `gorm:"size:100;not null;default:''" json:"college_address"`
	FacultyID           uint            `json:"faculty_id"`
	Organization        string          `gorm:"size:100;not null;default:''" json:"organization"`
	ResearchCentreID    *uint           `json:"research_centre_id"`
	Designation         string          `gorm:"size:100;not null;default:''" json:"designation"`
	GenderCode          string          `gorm:"size:50;not null;default:''" json:"gender_code"`
	LastDegree          string          `gorm:"size:100;not null;default:''" json:"last_degree"`
	DateOfBirth         *Date           `json:"date_of_birth"`
	PositionID          string          `gorm:"size:50;not null;default:''" json:"position_id"`
	BankAccountTypeCode string          `gorm:"size:50;not null;default:''" json:"bank_account_type_code"`
	BankCity            string          `gorm:"size:100;not null;default:''" json:"bank_city"`
	BankAccountNo       string          `gorm:"size:30;not null;default:''" json:"bank_account_no"`
	IFSCCode            string          `gorm:"column:ifsc_code;size:100;not null;default:''" json:"ifsc_code"`
	BankName            string          `gorm:"size:100;not null;default:''" json:"bank_name"`
	BranchName          string          `gorm:"size:100;not null;default:''" json:"branch_name"`
	PreviousExperience  string          `gorm:"size:100;not null;default:''" json:"previous_experience"`
	IsBarredCode        string          `gorm:"size:50;not null;default:''" json:"is_barred_code"`
	IsEmployee          bool            `json:"is_employee"`
	MaxScholars         int             `json:"max_scholars"`
	RecognitionDate     *Date           `json:"recognition_date"`
	Faculty             *Faculty        `gorm:"foreignKey:FacultyID" json:"faculty,omitempty"`
	ResearchCentre      *ResearchCentre `gorm:"foreignKey:ResearchCentreID" json:"research_centre,omitempty"`
	Subjects            []Subject       `gorm:"many2many:guide_subjects" json:"subjects,omitempty"`
}

type GuideSubject struct {
	GuideID   uint `gorm:"primaryKey"`
	SubjectID uint `gorm:"primaryKey"`
}

func (GuideSubject) TableName() string { return "guide_subjects" }

// PersonProfile is the shared co-guide / referee shape (no faculty).
type PersonProfile struct {
	LastName        string `gorm:"size:100;not null;default:''" json:"last_name"`
	FirstName       string `gorm:"size:100;not null;default:''" json:"first_name"`
	MiddleName      string `gorm:"size:100;not null;default:''" json:"middle_name"`
	Mobile          string `gorm:"size:15;not null;default:''" json:"mobile"`
	Email           string `gorm:"size:100;not null;default:''" json:"email"`
	StatusCode      string `gorm:"size:50;not null;default:''" json:"status_code"`
	Designation     string `gorm:"size:100;not null" json:"designation"`
	Organisation    string `gorm:"size:100;not null" json:"organisation"`
	GenderCode      string `gorm:"size:50;not null" json:"gender_code"`
	AddressLine1    string `gorm:"size:100;not null;default:''" json:"address_line1"`
	AddressLine2    string `gorm:"size:100;not null;default:''" json:"address_line2"`
	AddressLine3    string `gorm:"size:100;not null;default:''" json:"address_line3"`
	Phone           string `gorm:"size:15;not null" json:"phone"`
	MobileAlt       string `gorm:"size:15;not null" json:"mobile_alt"`
	EmailAlt        string `gorm:"size:100;not null" json:"email_alt"`
	AccountTypeCode string `gorm:"size:50;not null" json:"account_type_code"`
	AccountNo       string `gorm:"size:30;not null;default:''" json:"account_no"`
	BankName        string `gorm:"size:100;not null" json:"bank_name"`
	IFSCode         string `gorm:"column:ifs_code;size:100;not null" json:"ifs_code"`
	BranchName      string `gorm:"size:100;not null" json:"branch_name"`
	BranchCity      string `gorm:"size:100;not null" json:"branch_city"`
}

type CoGuide struct {
	Base
	PersonProfile
}

func (CoGuide) TableName() string { return "co_guides" }

type Referee struct {
	Base
	PersonProfile
	FacultyID uint     `json:"faculty_id"`
	Faculty   *Faculty `gorm:"foreignKey:FacultyID" json:"faculty,omitempty"`
}

type Scholar struct {
	Base
	LastName                                string          `gorm:"size:100;not null;default:''" json:"last_name"`
	FirstName                               string          `gorm:"size:100;not null;default:''" json:"first_name"`
	MiddleName                              string          `gorm:"size:100;not null;default:''" json:"middle_name"`
	Name                                    string          `gorm:"size:100;not null;default:''" json:"name"`
	Description                             string          `gorm:"size:100;not null;default:''" json:"description"`
	Address                                 string          `gorm:"size:100;not null;default:''" json:"address"`
	City                                    string          `gorm:"size:100;not null;default:''" json:"city"`
	State                                   string          `gorm:"size:100;not null;default:''" json:"state"`
	Country                                 string          `gorm:"size:100;not null;default:''" json:"country"`
	Pin                                     string          `gorm:"size:15;not null;default:''" json:"pin"`
	Phone                                   string          `gorm:"size:15;not null;default:''" json:"phone"`
	Mobile                                  string          `gorm:"size:15;not null;default:''" json:"mobile"`
	Email                                   string          `gorm:"size:100;not null;default:''" json:"email"`
	AadhaarNo                               string          `gorm:"size:20;not null;default:''" json:"aadhaar_no"`
	PRN                                     string          `gorm:"column:prn;size:20;not null" json:"prn"`
	IsEmployee                              bool            `json:"is_employee"`
	OrchidID                                string          `gorm:"column:orchid_id;size:30;not null;default:''" json:"orchid_id"`
	FileNo                                  string          `gorm:"size:15;not null" json:"file_no"`
	Scholarship                             string          `gorm:"size:30;not null;default:''" json:"scholarship"`
	PersonalDetailComment                   string          `gorm:"size:30;not null;default:''" json:"personal_detail_comment"`
	GenderCode                              string          `gorm:"size:50;not null;default:''" json:"gender_code"`
	CategoryCode                            string          `gorm:"size:50;not null;default:''" json:"category_code"`
	CaseNo                                  string          `gorm:"size:15;not null;default:''" json:"case_no"`
	YearOfAdmission                         string          `gorm:"size:15;not null;default:''" json:"year_of_admission"`
	DateOfProvisionalAdmission              *Date           `json:"date_of_provisional_admission"`
	RegistrationStatusCode                  string          `gorm:"size:50;not null;default:''" json:"registration_status_code"`
	ModeCode                                string          `gorm:"size:50;not null;default:''" json:"mode_code"`
	FacultyID                               *uint           `json:"faculty_id"`
	SubjectID                               *uint           `json:"subject_id"`
	ResearchCentreID                        *uint           `json:"research_centre_id"`
	GuideID                                 *uint           `json:"guide_id"`
	TuitionFee                              *float64        `json:"tuition_fee"`
	ProgramDetailComment                    string          `gorm:"size:150;not null;default:''" json:"program_detail_comment"`
	MeritListNo                             string          `gorm:"size:15;not null;default:''" json:"merit_list_no"`
	RegistrationComment                     string          `gorm:"size:150;not null;default:''" json:"registration_comment"`
	TotalFee                                *float64        `json:"total_fee"`
	FeeConcession                           *float64        `json:"fee_concession"`
	ActualFeeDue                            *float64        `json:"actual_fee_due"`
	EligibilityFee                          *float64        `json:"eligibility_fee"`
	EligibilityStatusCode                   string          `gorm:"size:50;not null;default:''" json:"eligibility_status_code"`
	AdditionalQualification                 string          `gorm:"size:50;not null;default:''" json:"additional_qualification"`
	ResultStatusCode                        string          `gorm:"size:50;not null;default:''" json:"result_status_code"`
	ResultDate                              *Date           `json:"result_date"`
	ResultGrade                             string          `gorm:"size:20;not null;default:''" json:"result_grade"`
	UniversityExamDate                      *Date           `json:"university_exam_date"`
	CourseWorkComment                       string          `gorm:"size:150;not null;default:''" json:"course_work_comment"`
	HeadOfDepartment                        string          `gorm:"size:100;not null;default:''" json:"head_of_department"`
	SeniorFacultyMember1                    string          `gorm:"size:100;not null;default:''" json:"senior_faculty_member1"`
	SeniorFacultyMember2                    string          `gorm:"size:100;not null;default:''" json:"senior_faculty_member2"`
	DateOfPreSubmissionRAC                  *Date           `json:"date_of_pre_submission_rac"`
	DateOfGuideReport                       *Date           `json:"date_of_guide_report"`
	DateOfRAC1                              *Date           `json:"date_of_rac1"`
	DateOfRAC2                              *Date           `json:"date_of_rac2"`
	DateOfRAC3                              *Date           `json:"date_of_rac3"`
	DateOfRAC4                              *Date           `json:"date_of_rac4"`
	DateOfRAC5                              *Date           `json:"date_of_rac5"`
	DateOfRAC6                              *Date           `json:"date_of_rac6"`
	DateOfRAC7                              *Date           `json:"date_of_rac7"`
	DateOfRAC8                              *Date           `json:"date_of_rac8"`
	DateOfRAC9                              *Date           `json:"date_of_rac9"`
	DateOfRAC10                             *Date           `json:"date_of_rac10"`
	ResearchComment                         string          `gorm:"size:150;not null;default:''" json:"research_comment"`
	DateOfRefereePanelApproval              *Date           `json:"date_of_referee_panel_approval"`
	Referee1ID                              *uint           `json:"referee1_id"`
	Referee2ID                              *uint           `json:"referee2_id"`
	Referee3ID                              *uint           `json:"referee3_id"`
	RefereeComments                         string          `gorm:"size:100;not null;default:''" json:"referee_comments"`
	IsThesisComplianceRequired              bool            `json:"is_thesis_compliance_required"`
	TitleOfThesis                           string          `gorm:"size:150;not null;default:''" json:"title_of_thesis"`
	DateOfThesisSubmission                  *Date           `json:"date_of_thesis_submission"`
	DateOfSynopsisCommunication             *Date           `json:"date_of_synopsis_communication"`
	DateOfThesisCommunication               *Date           `json:"date_of_thesis_communication"`
	DateOfRevivalOfReferee1Report           *Date           `json:"date_of_revival_of_referee1_report"`
	DateOfRevivalOfReferee2Report           *Date           `json:"date_of_revival_of_referee2_report"`
	RefereeReportComplianceRequired         bool            `json:"referee_report_compliance_required"`
	DateOfFinalGuideReport                  *Date           `json:"date_of_final_guide_report"`
	DateOfRemunerationPaidToReferee1        *Date           `json:"date_of_remuneration_paid_to_referee1"`
	DateOfRemunerationPaidToReferee2        *Date           `json:"date_of_remuneration_paid_to_referee2"`
	ThesisComments                          string          `gorm:"size:150;not null;default:''" json:"thesis_comments"`
	DateOfVivaExamination                   *Date           `json:"date_of_viva_examination"`
	VivaChairPerson                         string          `gorm:"size:150;not null;default:''" json:"viva_chair_person"`
	Venue                                   string          `gorm:"size:150;not null;default:''" json:"venue"`
	VivaExaminer                            string          `gorm:"size:100;not null;default:''" json:"viva_examiner"`
	DateOfReceivableOfVivaExaminationReport *Date           `json:"date_of_receivable_of_viva_examination_report"`
	DateOfRemunerationPaidToExaminer        *Date           `json:"date_of_remuneration_paid_to_examiner"`
	VivaComments                            string          `gorm:"size:120;not null;default:''" json:"viva_comments"`
	StatusCode                              string          `gorm:"size:50;not null;default:''" json:"status_code"`
	DateOfNotification                      *Date           `json:"date_of_notification"`
	NotificationDocument                    *Date           `json:"notification_document"`
	DateOfHonorariumPaidToGuide             *Date           `json:"date_of_honorarium_paid_to_guide"`
	DateOfAwardDuringConvocation            *Date           `json:"date_of_award_during_convocation"`
	DateOfAward                             *Date           `json:"date_of_award"`
	AwardedFileNo                           string          `gorm:"size:50;not null;default:''" json:"awarded_file_no"`
	DegreeCertificate                       string          `gorm:"size:150;not null;default:''" json:"degree_certificate"`
	DateOfThesisUpdationAtShodhGanga        *Date           `json:"date_of_thesis_updation_at_shodh_ganga"`
	ThesisURLAtShodhGanga                   string          `gorm:"column:thesis_url_at_shodh_ganga;size:100;not null;default:''" json:"thesis_url_at_shodh_ganga"`
	Faculty                                 *Faculty        `gorm:"foreignKey:FacultyID" json:"faculty,omitempty"`
	Subject                                 *Subject        `gorm:"foreignKey:SubjectID" json:"subject,omitempty"`
	ResearchCentre                          *ResearchCentre `gorm:"foreignKey:ResearchCentreID" json:"research_centre,omitempty"`
	Guide                                   *Guide          `gorm:"foreignKey:GuideID" json:"guide,omitempty"`
	Referee1                                *Referee        `gorm:"foreignKey:Referee1ID" json:"referee1,omitempty"`
	Referee2                                *Referee        `gorm:"foreignKey:Referee2ID" json:"referee2,omitempty"`
	Referee3                                *Referee        `gorm:"foreignKey:Referee3ID" json:"referee3,omitempty"`
}
