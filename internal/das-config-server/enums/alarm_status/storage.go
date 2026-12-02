package alarm_status

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strconv"
)

// canonical maps the status written by older Go producers to the Java name.
func (s AlarmStatus) canonical() AlarmStatus {
	if s == "1" {
		return IN_ALARMING
	}
	return s
}

func (s *AlarmStatus) Scan(value any) error {
	var raw string
	switch v := value.(type) {
	case nil:
	case string:
		raw = v
	case []byte:
		raw = string(v)
	case int64:
		raw = strconv.FormatInt(v, 10)
	default:
		return fmt.Errorf("unsupported alarm status database type %T", value)
	}
	*s = AlarmStatus(raw).canonical()
	return nil
}

func (s AlarmStatus) Value() (driver.Value, error) {
	return string(s.canonical()), nil
}

// UnmarshalJSON also accepts the numeric states exposed by the old Go model.
func (s *AlarmStatus) UnmarshalJSON(data []byte) error {
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		var number int64
		if err := json.Unmarshal(data, &number); err != nil {
			return err
		}
		raw = strconv.FormatInt(number, 10)
	}
	*s = AlarmStatus(raw).canonical()
	return nil
}

// StorageValues lets the active-status filter include older records.
// Bind the legacy alternative as a string to preserve it through driver.Valuer.
func (s AlarmStatus) StorageValues() []string {
	status := s.canonical()
	if status == IN_ALARMING {
		return []string{string(status), "1"}
	}
	return []string{string(status)}
}
