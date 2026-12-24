package superscalar

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strings"

	uuid "github.com/google/uuid"
)

// UUID stores 16 bytes and marshals as compact base62.
type UUID uuid.UUID

func NewUUID() UUID {
	return UUID(uuid.New())
}

func FromUUID(u uuid.UUID) UUID {
	return UUID(u)
}

// ParseUUID accepts compact base62 and the text formats supported by uuid.Parse.
func ParseUUID(s string) (UUID, error) {
	// Keep the Go text parser's established treatment of non-compact inputs.
	// Only the short form can be base62. A C string must never truncate it.
	if len(s) >= 1 && len(s) <= 22 {
		if strings.IndexByte(s, 0) >= 0 {
			return UUID{}, fmt.Errorf("invalid UUID with a NUL byte")
		}
		hex, err := callUUIDToHyphenated(s)
		if err != nil {
			return UUID{}, fmt.Errorf("invalid base62 UUID format: %w", err)
		}
		s = hex
	}
	parsed, err := uuid.Parse(s)
	if err != nil {
		return UUID{}, fmt.Errorf("invalid UUID format: %w", err)
	}
	return FromUUID(parsed), nil
}

func (u UUID) ToUUID() uuid.UUID {
	return uuid.UUID(u)
}

func (u UUID) String() string {
	value, err := callUUIDFromBytes(u)
	if err != nil {
		// All 16-byte values are valid. A failure means the binding is broken.
		panic(err)
	}
	return value
}

func (u UUID) MarshalJSON() ([]byte, error) {
	return json.Marshal(u.String())
}

func (u *UUID) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}

	parsed, err := ParseUUID(s)
	if err != nil {
		return err
	}

	*u = parsed
	return nil
}

func (u UUID) IsZero() bool {
	return u.ToUUID() == uuid.Nil
}

func (u UUID) Value() (driver.Value, error) {
	return u.ToUUID().String(), nil
}

func (u *UUID) Scan(src interface{}) error {
	if src == nil {
		*u = UUID{}
		return nil
	}

	switch v := src.(type) {
	case []byte:
		// 16 bytes is PostgreSQL binary format; anything else is text.
		if len(v) == 16 {
			var stdUUID uuid.UUID
			copy(stdUUID[:], v)
			*u = FromUUID(stdUUID)
			return nil
		}
		stdUUID, err := uuid.Parse(string(v))
		if err != nil {
			return fmt.Errorf("failed to parse UUID from bytes: %w", err)
		}
		*u = FromUUID(stdUUID)
		return nil
	case string:
		stdUUID, err := uuid.Parse(v)
		if err != nil {
			return fmt.Errorf("failed to parse UUID from string: %w", err)
		}
		*u = FromUUID(stdUUID)
		return nil
	default:
		return fmt.Errorf("unsupported type for UUID: %T", src)
	}
}

func (u UUID) Validate() (bool, []ValidationError) {
	return true, nil
}

func (u UUID) ValidateRequired() (bool, []ValidationError) {
	if u.IsZero() {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return true, nil
}
