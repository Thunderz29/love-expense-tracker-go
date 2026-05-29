package model

import "time"

type Expense struct {
	ID          uint `gorm:"primaryKey"`
	UserID      uint
	Title       string `gorm:"type:varchar(255)"`
	Category    string `gorm:"type:varchar(100)"`
	Amount      float64
	ExpenseDate time.Time
	Note        string `gorm:"type:text"`
	SplitBill   bool
	PartnerName string `gorm:"type:varchar(100)"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
