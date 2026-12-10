package models

import (
	"database/sql/driver"
	"fmt"
	"strings"
	"time"
)

// Date is a date-only value stored as a PostgreSQL date and exchanged as YYYY-MM-DD.
type Date struct {
	time.Time
}

func (Date) GormDataType() string { return "date" }

func (d Date) MarshalJSON() ([]byte, error) {
	if d.Time.IsZero() {
		return []byte("null"), nil
	}
	return []byte(`"` + d.Time.Format("2006-01-02") + `"`), nil
}

func (d *Date) UnmarshalJSON(b []byte) error {
	if d == nil {
		return fmt.Errorf("nil date")
	}
	s := strings.TrimSpace(string(b))
	if s == "null" || s == `""` || s == "" {
		d.Time = time.Time{}
		return nil
	}
	s = strings.Trim(s, `"`)
	parsed, err := parseDate(s)
	if err != nil {
		return err
	}
	d.Time = parsed
	return nil
}

func (d Date) Value() (driver.Value, error) {
	if d.Time.IsZero() {
		return nil, nil
	}
	return d.Time.Format("2006-01-02"), nil
}

func (d *Date) Scan(v any) error {
	if d == nil {
		return fmt.Errorf("nil date")
	}
	if v == nil {
		d.Time = time.Time{}
		return nil
	}
	switch t := v.(type) {
	case time.Time:
		d.Time = t
		return nil
	case string:
		parsed, err := parseDate(t)
		if err != nil {
			return err
		}
		d.Time = parsed
		return nil
	case []byte:
		parsed, err := parseDate(string(t))
		if err != nil {
			return err
		}
		d.Time = parsed
		return nil
	default:
		return fmt.Errorf("cannot scan %T into Date", v)
	}
}

func parseDate(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	if len(s) >= 10 {
		if t, err := time.Parse("2006-01-02", s[:10]); err == nil {
			return t, nil
		}
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t, nil
	}
	return time.Time{}, fmt.Errorf("invalid date %q", s)
}
