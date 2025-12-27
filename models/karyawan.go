package models

import (
    
    "time"
 
)

// User model untuk authentication
type Karyawan struct {
    ID        uint      `json:"id" gorm:"primaryKey"`
    Nama      string    `json:"nama" gorm:"not null;size:100"`
	Jabatan      string    `json:"jabatan" gorm:"not null;size:100"`
	Gaji      string    `json:"jabatan" gorm:"not null;size:100"`
    Email     string    `json:"email" gorm:"uniqueIndex;not null;size:100"`
    Password  string    `json:"-" gorm:"not null"` // json:"-" agar password tidak di-serialize ke JSON
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}
 
