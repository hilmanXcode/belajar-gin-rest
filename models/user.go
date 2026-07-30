package models

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	Id        uint           `gorm:"primaryKey" json:"id"`
	Name      string         `gorm:"type:varchar(200);not null" json:"name"`
	Email     string         `gorm:"type:varchar(100);not null;uniqueIndex" json:"email" `
	Password  string         `gorm:"type:TEXT;not null" json:"-"`
	CreatedAt time.Time      `json:"created_at"`
	UpadteAt  time.Time      `json:"updateat"`
	DeletedAt gorm.DeletedAt `json:"-"`
	Profile   Profile        `json:"profile,omitempty" gorm:"foreignKey:UserID"`
	Posts     []Post         `json:"posts,omitempty" gorm:"foreignKey:UserID"`
	Hobbies   []Hobby        `json:"hobbies,omitempty" gorm:"many2many:user_hobbies;"`
}

// ==========================================
// PROFILE (relasi ONE TO ONE dengan User)
// ==========================================
type Profile struct {
	Id        uint      `json:"id" gorm:"primaryKey"`
	UserID    uint      `json:"user_id" gorm:"uniqueIndex;not null"` // uniqueIndex -> memastikan 1 user hanya 1 profile
	Phone     string    `json:"phone" gorm:"size:20"`
	Address   string    `json:"address" gorm:"size:255"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ==========================================
// POST (relasi ONE TO MANY: User -> Posts)
// ==========================================
type Post struct {
	Id        uint      `json:"id" gorm:"primaryKey"`
	UserID    uint      `json:"user_id" gorm:"not null;index"` // FK ke User
	Title     string    `json:"title" gorm:"size:255;not null"`
	Content   string    `json:"content" gorm:"type:text"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ==========================================
// HOBBY (relasi MANY TO MANY: User <-> Hobby)
// ==========================================
type Hobby struct {
	Id        uint      `json:"id" gorm:"primaryKey"`
	Name      string    `json:"name" gorm:"size:100;uniqueIndex;not null"` // contoh: membaca, gaming, olahraga
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Users []User `json:"-" gorm:"many2many:user_hobbies;"` // relasi balik (opsional)
}
