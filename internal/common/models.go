package common

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

// StringArray represents a PostgreSQL text array
type StringArray []string

// Scan implements the Scanner interface for database/sql
func (sa *StringArray) Scan(value interface{}) error {
	if value == nil {
		*sa = StringArray{}
		return nil
	}
	
	switch v := value.(type) {
	case string:
		// Remove curly braces and split by comma
		if v == "{}" {
			*sa = StringArray{}
			return nil
		}
		
		v = strings.Trim(v, "{}")
		if v == "" {
			*sa = StringArray{}
			return nil
		}
		
		parts := strings.Split(v, ",")
		result := make([]string, len(parts))
		for i, part := range parts {
			result[i] = strings.Trim(part, `"`)
		}
		*sa = StringArray(result)
		return nil
	case []byte:
		return sa.Scan(string(v))
	default:
		return fmt.Errorf("cannot scan %T into StringArray", value)
	}
}

// Value implements the driver Valuer interface
func (sa StringArray) Value() (driver.Value, error) {
	if len(sa) == 0 {
		return "{}", nil
	}
	
	quoted := make([]string, len(sa))
	for i, s := range sa {
		quoted[i] = fmt.Sprintf(`"%s"`, strings.ReplaceAll(s, `"`, `\"`))
	}
	
	return fmt.Sprintf("{%s}", strings.Join(quoted, ",")), nil
}

// MarshalJSON implements json.Marshaler
func (sa StringArray) MarshalJSON() ([]byte, error) {
	return json.Marshal([]string(sa))
}

// UnmarshalJSON implements json.Unmarshaler
func (sa *StringArray) UnmarshalJSON(data []byte) error {
	var arr []string
	if err := json.Unmarshal(data, &arr); err != nil {
		return err
	}
	*sa = StringArray(arr)
	return nil
}

type User struct {
	gorm.Model

	ID        int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	Username  string    `gorm:"uniqueIndex;not null" json:"username"`
	Email     string    `gorm:"uniqueIndex;not null" json:"email"`
	Password  string    `gorm:"not null" json:"-"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	Role      string    `gorm:"default:user" json:"role"`
	IsActive  bool      `gorm:"default:true" json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Blog struct {
	gorm.Model

	ID          int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	Title       string    `gorm:"not null" json:"title"`
	Content     string    `gorm:"type:text;not null" json:"content"`
	Slug        string    `gorm:"uniqueIndex;not null" json:"slug"`
	Excerpt     string    `json:"excerpt"`
	AuthorID    int64     `gorm:"not null" json:"author_id"`
	Author      User      `gorm:"foreignKey:AuthorID" json:"author,omitempty"`
	Status      string    `gorm:"default:draft" json:"status"` // draft, published, archived
	Tags        StringArray `gorm:"type:text[]" json:"tags"`
	ViewCount   int       `gorm:"default:0" json:"view_count"`
	PublishedAt *time.Time `json:"published_at,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// TableName returns the table name for the model
func (User) TableName() string {
	return "users"
}

func (Blog) TableName() string {
	return "blogs"
}
