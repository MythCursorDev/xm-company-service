package company

import (
	"time"

	"github.com/google/uuid"
)

type Type string

const (
	TypeCorporations     Type = "Corporations"
	TypeNonProfit        Type = "NonProfit"
	TypeCooperative      Type = "Cooperative"
	TypeSoleProprietorship Type = "Sole Proprietorship"
)

var ValidTypes = map[Type]bool{
	TypeCorporations:       true,
	TypeNonProfit:          true,
	TypeCooperative:        true,
	TypeSoleProprietorship: true,
}

func IsValidType(t Type) bool {
	return ValidTypes[t]
}

type Company struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	Name        string    `gorm:"uniqueIndex;not null;size:15" json:"name"`
	Description *string   `gorm:"size:3000" json:"description,omitempty"`
	Employees   int       `gorm:"not null" json:"employees"`
	Registered  bool      `gorm:"not null" json:"registered"`
	Type        Type      `gorm:"type:varchar(50);not null" json:"type"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (Company) TableName() string {
	return "companies"
}
