package models

import (
    "errors"
    "time"

    "golang.org/x/crypto/bcrypt"
    "gorm.io/gorm"
)

// User model untuk authentication
type User struct {
    ID        uint      `json:"id" gorm:"primaryKey"`
    Name      string    `json:"name" gorm:"not null;size:100"`
    Email     string    `json:"email" gorm:"uniqueIndex;not null;size:100"`
    Password  string    `json:"-" gorm:"not null"` // json:"-" agar password tidak di-serialize ke JSON
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}

// TableName menentukan nama table di database
func (User) TableName() string {
    return "users"
}

// BeforeCreate adalah hook yang dipanggil sebelum create user
func (u *User) BeforeCreate(tx *gorm.DB) error {
    // Validasi tambahan sebelum create
    if len(u.Password) < 6 {
        return errors.New("password must be at least 6 characters")
    }

    // Hash password sebelum save ke database
    hashedPassword, err := u.HashPassword(u.Password)
    if err != nil {
        return err
    }
    u.Password = hashedPassword

    return nil
}

// HashPassword mengenkripsi password menggunakan bcrypt
//https://qadrlabs.com/post/rest-api-authentication-dengan-go-dan-gin-part-1
func (u *User) HashPassword(password string) (string, error) {
    // bcrypt.DefaultCost adalah 10, yang merupakan balance yang baik antara security dan performance
    bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
    if err != nil {
        return "", err
    }
    return string(bytes), nil
}

// CheckPassword memverifikasi password dengan hash yang tersimpan
func (u *User) CheckPassword(password string) error {
    return bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password))
}

// PublicUser adalah struktur untuk response API (tanpa password)
type PublicUser struct {
    ID        uint      `json:"id"`
    Name      string    `json:"name"`
    Email     string    `json:"email"`
    CreatedAt time.Time `json:"created_at"`
}

// ToPublicUser mengkonversi User ke PublicUser untuk response API
func (u *User) ToPublicUser() PublicUser {
    return PublicUser{
        ID:        u.ID,
        Name:      u.Name,
        Email:     u.Email,
        CreatedAt: u.CreatedAt,
    }
}