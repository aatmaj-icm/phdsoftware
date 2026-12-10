package service

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"sort"
	"strconv"
	"strings"

	"phdsoftware/internal/audit"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/xuri/excelize/v2"
	"gorm.io/gorm"
)

type Page[T any] struct {
	Data     []T   `json:"data"`
	Total    int64 `json:"total"`
	Page     int   `json:"page"`
	PageSize int   `json:"page_size"`
}

type Resource[T any] struct {
	Path       string
	Entity     string
	SearchCols []string
	Preload    func(*gorm.DB) *gorm.DB
	Prepare    func(*T)
	Validate   func(db *gorm.DB, row *T) error
	Referenced func(db *gorm.DB, id uint) error
	BeforeSave func(tx *gorm.DB, row *T) error
}

type master interface {
	list(db *gorm.DB, q string, page, ps int) (any, error)
	get(db *gorm.DB, id uint) (any, error)
	create(db *gorm.DB, actor uint, body []byte) (any, error)
	update(db *gorm.DB, actor uint, id uint, body []byte) (any, error)
	del(db *gorm.DB, actor uint, id uint) error
	export(db *gorm.DB, format, q string) (string, string, []byte, error)
}

type typed[T any] struct{ res Resource[T] }

func (t typed[T]) list(db *gorm.DB, q string, page, ps int) (any, error) {
	base := func() *gorm.DB {
		return applySearch(db.Model(new(T)), q, t.res.SearchCols)
	}
	var total int64
	if err := base().Count(&total).Error; err != nil {
		return nil, err
	}
	find := base()
	if t.res.Preload != nil {
		find = t.res.Preload(find)
	}
	var rows []T
	if err := find.Order("id asc").Offset((page - 1) * ps).Limit(ps).Find(&rows).Error; err != nil {
		return nil, err
	}
	if rows == nil {
		rows = []T{}
	}
	return Page[T]{Data: rows, Total: total, Page: page, PageSize: ps}, nil
}

func (t typed[T]) get(db *gorm.DB, id uint) (any, error) {
	row := new(T)
	q := db
	if t.res.Preload != nil {
		q = t.res.Preload(db)
	}
	err := q.First(row, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, NotFound("not found")
	}
	if err != nil {
		return nil, err
	}
	return row, nil
}

func (t typed[T]) create(db *gorm.DB, actor uint, body []byte) (any, error) {
	row, err := t.decode(body)
	if err != nil {
		return nil, err
	}
	setID(row, 0)
	if err := t.prepare(db, row); err != nil {
		return nil, err
	}
	err = db.Transaction(func(tx *gorm.DB) error {
		if t.res.BeforeSave != nil {
			if err := t.res.BeforeSave(tx, row); err != nil {
				return err
			}
		}
		if err := tx.Create(row).Error; err != nil {
			return mapDB(err)
		}
		return audit.Write(tx, actor, "create", t.res.Entity, idOf(row), nil, row)
	})
	if err != nil {
		return nil, err
	}
	return t.get(db, idOf(row))
}

func (t typed[T]) update(db *gorm.DB, actor uint, id uint, body []byte) (any, error) {
	row, err := t.decode(body)
	if err != nil {
		return nil, err
	}
	setID(row, id)
	if err := t.prepare(db, row); err != nil {
		return nil, err
	}
	err = db.Transaction(func(tx *gorm.DB) error {
		existing := new(T)
		if err := tx.First(existing, id).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return NotFound("not found")
			}
			return err
		}
		if t.res.BeforeSave != nil {
			if err := t.res.BeforeSave(tx, row); err != nil {
				return err
			}
		}
		cols := columnMap(row)
		if err := tx.Model(existing).Updates(cols).Error; err != nil {
			return mapDB(err)
		}
		return audit.Write(tx, actor, "update", t.res.Entity, id, existing, row)
	})
	if err != nil {
		return nil, err
	}
	return t.get(db, id)
}

func (t typed[T]) del(db *gorm.DB, actor uint, id uint) error {
	return db.Transaction(func(tx *gorm.DB) error {
		existing := new(T)
		if err := tx.First(existing, id).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return NotFound("not found")
			}
			return err
		}
		if t.res.Referenced != nil {
			if err := t.res.Referenced(tx, id); err != nil {
				return err
			}
		}
		if err := tx.Model(existing).Update("deleted_by", actor).Error; err != nil {
			return err
		}
		if err := tx.Delete(existing).Error; err != nil {
			return err
		}
		return audit.Write(tx, actor, "delete", t.res.Entity, id, existing, nil)
	})
}

func (t typed[T]) export(db *gorm.DB, format, q string) (string, string, []byte, error) {
	format = strings.ToLower(strings.TrimSpace(format))
	if format != "csv" && format != "xlsx" {
		return "", "", nil, BadRequest("format must be csv or xlsx")
	}
	var rows []T
	if err := applySearch(db.Model(new(T)), q, t.res.SearchCols).Order("id asc").Find(&rows).Error; err != nil {
		return "", "", nil, err
	}
	headers, data := tabular(rows)
	name := t.res.Path + "." + format
	if format == "csv" {
		b, err := csvBytes(headers, data)
		return name, "text/csv; charset=utf-8", b, err
	}
	b, err := xlsxBytes(headers, data)
	return name, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", b, err
}

func (t typed[T]) decode(body []byte) (*T, error) {
	if len(bytes.TrimSpace(body)) == 0 {
		return nil, BadRequest("invalid json")
	}
	row := new(T)
	if err := json.Unmarshal(body, row); err != nil {
		return nil, BadRequest("invalid json")
	}
	return row, nil
}

func (t typed[T]) prepare(db *gorm.DB, row *T) error {
	clearAssocs(row)
	normalize(row)
	if t.res.Prepare != nil {
		t.res.Prepare(row)
	}
	if err := checkFields(row); err != nil {
		return err
	}
	if t.res.Validate != nil {
		if err := t.res.Validate(db, row); err != nil {
			return err
		}
	}
	return nil
}

func applySearch(db *gorm.DB, q string, cols []string) *gorm.DB {
	q = strings.TrimSpace(q)
	if q == "" || len(cols) == 0 {
		return db
	}
	escaped := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(q)
	like := "%" + escaped + "%"
	parts := make([]string, len(cols))
	args := make([]any, len(cols))
	for i, c := range cols {
		parts[i] = c + " ILIKE ? ESCAPE '\\'"
		args[i] = like
	}
	return db.Where("("+strings.Join(parts, " OR ")+")", args...)
}

func tabular[T any](rows []T) ([]string, [][]string) {
	proto := scalarMap(new(T))
	headers := make([]string, 0, len(proto))
	for k := range proto {
		headers = append(headers, k)
	}
	sort.Strings(headers)
	out := make([][]string, len(rows))
	for i := range rows {
		m := scalarMap(&rows[i])
		line := make([]string, len(headers))
		for j, h := range headers {
			line[j] = m[h]
		}
		out[i] = line
	}
	return headers, out
}

func scalarMap(v any) map[string]string {
	b, _ := json.Marshal(v)
	var raw map[string]any
	_ = json.Unmarshal(b, &raw)
	out := map[string]string{}
	for k, val := range raw {
		switch val.(type) {
		case map[string]any, []any:
			continue
		default:
			out[k] = stringify(val)
		}
	}
	return out
}

func stringify(v any) string {
	if v == nil {
		return ""
	}
	switch t := v.(type) {
	case string:
		return t
	case float64:
		if t == float64(int64(t)) {
			return strconv.FormatInt(int64(t), 10)
		}
		return strconv.FormatFloat(t, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(t)
	default:
		b, _ := json.Marshal(t)
		s := string(b)
		if s == "null" {
			return ""
		}
		return strings.Trim(s, `"`)
	}
}

func csvBytes(headers []string, rows [][]string) ([]byte, error) {
	buf := &bytes.Buffer{}
	w := csv.NewWriter(buf)
	if err := w.Write(headers); err != nil {
		return nil, err
	}
	for _, row := range rows {
		if err := w.Write(row); err != nil {
			return nil, err
		}
	}
	w.Flush()
	return buf.Bytes(), w.Error()
}

func xlsxBytes(headers []string, rows [][]string) ([]byte, error) {
	f := excelize.NewFile()
	defer f.Close()
	sheet := f.GetSheetName(0)
	head := make([]any, len(headers))
	for i, h := range headers {
		head[i] = h
	}
	if err := f.SetSheetRow(sheet, "A1", &head); err != nil {
		return nil, err
	}
	for i, row := range rows {
		vals := make([]any, len(row))
		for j, c := range row {
			vals[j] = c
		}
		cell, err := excelize.CoordinatesToCellName(1, i+2)
		if err != nil {
			return nil, err
		}
		if err := f.SetSheetRow(sheet, cell, &vals); err != nil {
			return nil, err
		}
	}
	buf, err := f.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

var constraintMsg = map[string]string{
	"faculties_description_active_uidx": "faculty description already exists",
	"subjects_code_active_uidx":         "subject code already exists",
	"research_centres_code_active_uidx": "research centre code already exists",
	"fees_fac_sub_cat_active_uidx":      "fees combination already exists",
	"scholars_prn_active_uidx":          "scholar prn already exists",
	"scholars_file_no_active_uidx":      "scholar file number already exists",
	"research_centre_subjects_pkey":     "research centre subject pair already exists",
	"guide_subjects_pkey":               "guide subject pair already exists",
}

func mapDB(err error) error {
	if err == nil {
		return nil
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		if msg, ok := constraintMsg[pgErr.ConstraintName]; ok {
			return Conflict(msg)
		}
		return Conflict("duplicate value")
	}
	if errors.Is(err, gorm.ErrDuplicatedKey) || strings.Contains(err.Error(), "23505") {
		return Conflict("duplicate value")
	}
	return err
}
