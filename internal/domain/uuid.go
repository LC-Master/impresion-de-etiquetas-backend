package domain

import (
	"crypto/rand"
	"database/sql/driver"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

type UUID [16]byte

var NilUUID UUID

func NewUUID() UUID {
	var u UUID
	_, _ = rand.Read(u[:])
	u[6] = (u[6] & 0x0f) | 0x40
	u[8] = (u[8] & 0x3f) | 0x80
	return u
}

func ParseUUID(s string) (UUID, error) {
	var u UUID
	cleaned := strings.TrimSpace(s)
	cleaned = strings.TrimPrefix(cleaned, "{")
	cleaned = strings.TrimSuffix(cleaned, "}")
	cleaned = strings.ReplaceAll(cleaned, "-", "")
	if len(cleaned) != 32 {
		return NilUUID, fmt.Errorf("invalid uuid format: %q", s)
	}
	b, err := hex.DecodeString(cleaned)
	if err != nil || len(b) != 16 {
		return NilUUID, fmt.Errorf("invalid uuid hex: %q", s)
	}
	copy(u[:], b)
	return u, nil
}

func (u UUID) IsZero() bool {
	return u == NilUUID
}

func (u UUID) String() string {
	var buf [36]byte
	hex.Encode(buf[0:8], u[0:4])
	buf[8] = '-'
	hex.Encode(buf[9:13], u[4:6])
	buf[13] = '-'
	hex.Encode(buf[14:18], u[6:8])
	buf[18] = '-'
	hex.Encode(buf[19:23], u[8:10])
	buf[23] = '-'
	hex.Encode(buf[24:36], u[10:16])
	return string(buf[:])
}

func (u *UUID) Scan(src any) error {
	if src == nil {
		*u = NilUUID
		return nil
	}

	switch v := src.(type) {
	case UUID:
		*u = v
		return nil
	case [16]byte:
		*u = fromMSSQLMixedEndian(v[:])
		return nil
	case []byte:
		if len(v) == 16 {
			*u = fromMSSQLMixedEndian(v)
			return nil
		}
		parsed, err := ParseUUID(string(v))
		if err != nil {
			return err
		}
		*u = parsed
		return nil
	case string:
		if strings.TrimSpace(v) == "" {
			*u = NilUUID
			return nil
		}
		parsed, err := ParseUUID(v)
		if err != nil {
			return err
		}
		*u = parsed
		return nil
	default:
		return fmt.Errorf("cannot scan type %T into domain.UUID", src)
	}
}

func (u UUID) Value() (driver.Value, error) {
	return u.String(), nil
}

func (u UUID) MarshalText() ([]byte, error) {
	return []byte(u.String()), nil
}

func (u *UUID) UnmarshalText(text []byte) error {
	if len(text) == 0 {
		*u = NilUUID
		return nil
	}
	parsed, err := ParseUUID(string(text))
	if err != nil {
		return err
	}
	*u = parsed
	return nil
}

func (u UUID) MarshalJSON() ([]byte, error) {
	return json.Marshal(u.String())
}

func (u *UUID) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		*u = NilUUID
		return nil
	}
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return errors.New("uuid must be a JSON string")
	}
	if strings.TrimSpace(s) == "" {
		*u = NilUUID
		return nil
	}
	parsed, err := ParseUUID(s)
	if err != nil {
		return err
	}
	*u = parsed
	return nil
}

func fromMSSQLMixedEndian(b []byte) UUID {
	var u UUID
	u[0], u[1], u[2], u[3] = b[3], b[2], b[1], b[0]
	u[4], u[5] = b[5], b[4]
	u[6], u[7] = b[7], b[6]
	copy(u[8:16], b[8:16])
	return u
}
