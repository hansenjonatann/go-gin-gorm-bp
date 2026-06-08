package entity

type Example struct {
	ID   uint   `gorm:"primaryKey"`
	Name string `gorm:"column:name"`
}