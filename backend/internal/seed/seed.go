package seed

import (
	"phdsoftware/internal/models"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type lookupSeed struct {
	Code   string
	Values [][2]string
}

func Run(db *gorm.DB) error {
	for i, group := range lookups() {
		_ = i
		for order, pair := range group.Values {
			row := models.LookupValue{LookupCode: group.Code, ValueCode: pair[0], Label: pair[1], SortOrder: order}
			err := db.Where(models.LookupValue{LookupCode: group.Code, ValueCode: pair[0]}).
				Assign(models.LookupValue{Label: pair[1], SortOrder: order}).
				FirstOrCreate(&row).Error
			if err != nil {
				return err
			}
		}
	}
	for _, u := range users() {
		hash, err := bcrypt.GenerateFromPassword([]byte(u.password), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		row := models.User{Email: u.email, PasswordHash: string(hash), Role: u.role, Name: u.name}
		err = db.Where(models.User{Email: u.email}).
			Assign(models.User{PasswordHash: string(hash), Role: u.role, Name: u.name}).
			FirstOrCreate(&row).Error
		if err != nil {
			return err
		}
	}
	return nil
}

type seedUser struct {
	email, password, role, name string
}

func users() []seedUser {
	return []seedUser{
		{"admin@phd.local", "Admin@123", "admin", "Admin"},
		{"entry@phd.local", "Entry@123", "data_entry", "Data Entry"},
		{"viewer@phd.local", "Viewer@123", "viewer", "Viewer"},
	}
}

func lookups() []lookupSeed {
	return []lookupSeed{
		{"gender", [][2]string{{"male", "Male"}, {"female", "Female"}, {"other", "Other"}}},
		{"bank_account_type", [][2]string{{"savings", "Savings"}, {"current", "Current"}}},
		{"registration_status", [][2]string{{"provisional", "Provisional"}, {"registered", "Registered"}, {"cancelled", "Cancelled"}, {"completed", "Completed"}}},
		{"category", [][2]string{{"open", "Open"}, {"obc", "OBC"}, {"sc", "SC"}, {"st", "ST"}, {"ews", "EWS"}, {"nri", "NRI"}}},
		{"mode", [][2]string{{"full_time", "Full time"}, {"part_time", "Part time"}}},
		{"eligibility_status", [][2]string{{"pending", "Pending"}, {"eligible", "Eligible"}, {"not_eligible", "Not eligible"}}},
		{"result_status", [][2]string{{"pass", "Pass"}, {"fail", "Fail"}, {"absent", "Absent"}}},
		{"guide_barred", [][2]string{{"no", "No"}, {"yes", "Yes"}}},
		{"fees_status", [][2]string{{"active", "Active"}, {"inactive", "Inactive"}}},
		{"referee_status", [][2]string{{"active", "Active"}, {"inactive", "Inactive"}}},
	}
}
