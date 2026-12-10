package service

import (
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"phdsoftware/internal/models"

	"gorm.io/gorm"
)

var (
	alnumRe = regexp.MustCompile(`^[A-Za-z0-9]*$`)
	emailRe = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)
	alnum   = map[string]bool{
		"mobile": true, "phone": true, "mobile_alt": true, "pin": true,
		"aadhaar_no": true, "prn": true, "orchid_id": true, "file_no": true,
		"case_no": true, "year_of_admission": true, "merit_list_no": true,
		"result_grade": true, "awarded_file_no": true, "bank_account_no": true,
		"account_no": true,
	}
	emails = map[string]bool{"email": true, "email_alt": true}
)

func normalize(v any) {
	rv := deref(reflect.ValueOf(v))
	trimWalk(rv)
	nilZeroIDs(rv)
}

func checkFields(v any) error {
	rv := deref(reflect.ValueOf(v))
	return checkWalk(rv)
}

func deref(rv reflect.Value) reflect.Value {
	if rv.Kind() == reflect.Pointer {
		return rv.Elem()
	}
	return rv
}

func trimWalk(rv reflect.Value) {
	if rv.Kind() != reflect.Struct {
		return
	}
	rt := rv.Type()
	for i := 0; i < rt.NumField(); i++ {
		sf := rt.Field(i)
		fv := rv.Field(i)
		if !fv.CanSet() {
			continue
		}
		if sf.Anonymous && fv.Kind() == reflect.Struct && sf.Type != reflect.TypeOf(gorm.DeletedAt{}) {
			trimWalk(fv)
			continue
		}
		if fv.Kind() == reflect.String {
			fv.SetString(strings.TrimSpace(fv.String()))
		}
	}
}

func nilZeroIDs(rv reflect.Value) {
	if rv.Kind() != reflect.Struct {
		return
	}
	rt := rv.Type()
	for i := 0; i < rt.NumField(); i++ {
		sf := rt.Field(i)
		fv := rv.Field(i)
		if sf.Anonymous && fv.Kind() == reflect.Struct && sf.Type != reflect.TypeOf(gorm.DeletedAt{}) {
			nilZeroIDs(fv)
			continue
		}
		if fv.Kind() == reflect.Pointer && fv.Type().Elem().Kind() == reflect.Uint && !fv.IsNil() && fv.Elem().Uint() == 0 {
			fv.Set(reflect.Zero(fv.Type()))
		}
	}
}

func checkWalk(rv reflect.Value) error {
	if rv.Kind() != reflect.Struct {
		return nil
	}
	rt := rv.Type()
	for i := 0; i < rt.NumField(); i++ {
		sf := rt.Field(i)
		fv := rv.Field(i)
		if sf.Anonymous && fv.Kind() == reflect.Struct && sf.Type != reflect.TypeOf(gorm.DeletedAt{}) {
			if err := checkWalk(fv); err != nil {
				return err
			}
			continue
		}
		if fv.Kind() != reflect.String {
			continue
		}
		name := jsonName(sf)
		val := fv.String()
		if n := gormSize(sf.Tag.Get("gorm")); n > 0 && utf8.RuneCountInString(val) > n {
			return BadRequest(name + " exceeds " + strconv.Itoa(n) + " characters")
		}
		if alnum[name] && !alnumRe.MatchString(val) {
			return BadRequest(name + " must be alphanumeric")
		}
		if emails[name] && val != "" && !emailRe.MatchString(val) {
			return BadRequest(name + " is invalid")
		}
	}
	return nil
}

func jsonName(sf reflect.StructField) string {
	tag := sf.Tag.Get("json")
	if tag == "" || tag == "-" {
		return strings.ToLower(sf.Name)
	}
	return strings.Split(tag, ",")[0]
}

func gormSize(tag string) int {
	for _, part := range strings.Split(tag, ";") {
		part = strings.TrimSpace(part)
		if strings.HasPrefix(part, "size:") {
			n, _ := strconv.Atoi(strings.TrimPrefix(part, "size:"))
			return n
		}
	}
	return 0
}

func columnName(sf reflect.StructField) string {
	for _, part := range strings.Split(sf.Tag.Get("gorm"), ";") {
		part = strings.TrimSpace(part)
		if strings.HasPrefix(part, "column:") {
			return strings.TrimPrefix(part, "column:")
		}
	}
	name := jsonName(sf)
	if name == "" || name == "-" {
		return ""
	}
	return name
}

func clearAssocs(v any) {
	rv := reflect.ValueOf(v)
	if rv.Kind() != reflect.Pointer {
		return
	}
	clearRV(rv.Elem())
}

func clearRV(rv reflect.Value) {
	if rv.Kind() != reflect.Struct {
		return
	}
	rt := rv.Type()
	for i := 0; i < rt.NumField(); i++ {
		sf := rt.Field(i)
		fv := rv.Field(i)
		if !fv.CanSet() {
			continue
		}
		if sf.Anonymous && fv.Kind() == reflect.Struct && sf.Type != reflect.TypeOf(gorm.DeletedAt{}) {
			clearRV(fv)
			continue
		}
		if fv.Kind() == reflect.Slice && fv.Type().Elem().Kind() == reflect.Struct {
			fv.Set(reflect.Zero(fv.Type()))
			continue
		}
		if fv.Kind() == reflect.Pointer && fv.Type().Elem().Kind() == reflect.Struct {
			if _, ok := fv.Type().Elem().FieldByName("ID"); ok {
				fv.Set(reflect.Zero(fv.Type()))
			}
		}
	}
}

func columnMap(row any) map[string]any {
	m := map[string]any{}
	collectColumns(deref(reflect.ValueOf(row)), m)
	delete(m, "id")
	delete(m, "created_at")
	delete(m, "deleted_at")
	delete(m, "deleted_by")
	m["updated_at"] = time.Now().UTC()
	return m
}

func collectColumns(rv reflect.Value, m map[string]any) {
	rt := rv.Type()
	for i := 0; i < rt.NumField(); i++ {
		sf := rt.Field(i)
		fv := rv.Field(i)
		if sf.Anonymous && fv.Kind() == reflect.Struct && sf.Type != reflect.TypeOf(gorm.DeletedAt{}) && sf.Type != reflect.TypeOf(time.Time{}) {
			if sf.Name == "Base" || sf.Type.Name() == "Base" || sf.Type.Name() == "PersonProfile" || sf.Anonymous {
				collectColumns(fv, m)
				continue
			}
		}
		switch sf.Name {
		case "ID", "CreatedAt", "DeletedAt", "DeletedBy":
			continue
		}
		if fv.Kind() == reflect.Slice {
			continue
		}
		if fv.Kind() == reflect.Pointer && fv.Type().Elem().Kind() == reflect.Struct {
			if _, ok := fv.Type().Elem().FieldByName("ID"); ok {
				continue
			}
		}
		col := columnName(sf)
		if col == "" || col == "-" {
			continue
		}
		gormTag := sf.Tag.Get("gorm")
		if strings.Contains(gormTag, "foreignKey") || strings.Contains(gormTag, "many2many") {
			continue
		}
		m[col] = fieldValue(fv)
	}
}

func fieldValue(fv reflect.Value) any {
	if !fv.IsValid() {
		return nil
	}
	if fv.Kind() == reflect.Pointer {
		if fv.IsNil() {
			return nil
		}
		return fieldValue(fv.Elem())
	}
	if fv.Type() == reflect.TypeOf(models.Date{}) {
		d := fv.Interface().(models.Date)
		if d.IsZero() {
			return nil
		}
		return d.Format("2006-01-02")
	}
	if fv.Type() == reflect.TypeOf(time.Time{}) {
		t := fv.Interface().(time.Time)
		if t.IsZero() {
			return nil
		}
		return t
	}
	if fv.Type() == reflect.TypeOf(gorm.DeletedAt{}) {
		return nil
	}
	return fv.Interface()
}

func idOf(v any) uint {
	rv := deref(reflect.ValueOf(v))
	f := rv.FieldByName("ID")
	if !f.IsValid() {
		return 0
	}
	return uint(f.Uint())
}

func setID(v any, id uint) {
	rv := deref(reflect.ValueOf(v))
	f := rv.FieldByName("ID")
	if f.IsValid() && f.CanSet() {
		f.SetUint(uint64(id))
	}
}
