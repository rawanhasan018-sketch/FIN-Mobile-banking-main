package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/big"
	"time"

	"bkash/internal/db"
	"bkash/internal/models"
)

func HashPassword(password string) string {
	// Add a static app salt + sha256 (for demo purposes)
	salted := "bkash_salt_2024_" + password
	h := sha256.Sum256([]byte(salted))
	return hex.EncodeToString(h[:])
}

func CheckPassword(password, hash string) bool {
	return HashPassword(password) == hash
}

func HashPIN(pin string) string {
	salted := "bkash_pin_salt_" + pin
	h := sha256.Sum256([]byte(salted))
	return hex.EncodeToString(h[:])
}

func CheckPIN(pin, hash string) bool {
	return HashPIN(pin) == hash
}

func GenerateOTP() string {
	n, _ := rand.Int(rand.Reader, big.NewInt(900000))
	return fmt.Sprintf("%06d", n.Int64()+100000)
}

func GenerateReference() string {
	b := make([]byte, 8)
	rand.Read(b)
	return fmt.Sprintf("TXN%s%d", hex.EncodeToString(b)[:8], time.Now().Unix())
}

func SaveOTP(phone, otp string) error {
	expires := time.Now().Add(5 * time.Minute)
	_, err := db.DB.Exec(
		`INSERT INTO otps (phone, otp, expires_at) VALUES (?,?,?)`,
		phone, otp, expires,
	)
	return err
}

func VerifyOTP(phone, otp string) bool {
	var id int64
	var used int
	err := db.DB.QueryRow(
		`SELECT id, used FROM otps WHERE phone=? AND otp=? AND expires_at > datetime('now') ORDER BY id DESC LIMIT 1`,
		phone, otp,
	).Scan(&id, &used)
	if err != nil || used == 1 {
		return false
	}
	db.DB.Exec(`UPDATE otps SET used=1 WHERE id=?`, id)
	return true
}

func GetUserByPhone(phone string) (*models.User, error) {
	u := &models.User{}
	var isAgent int
	err := db.DB.QueryRow(
		`SELECT id, name, phone, COALESCE(email,''), password_hash, pin_hash, balance, is_agent, created_at FROM users WHERE phone=?`,
		phone,
	).Scan(&u.ID, &u.Name, &u.Phone, &u.Email, &u.PasswordHash, &u.PinHash, &u.Balance, &isAgent, &u.CreatedAt)
	if err != nil {
		return nil, err
	}
	u.IsAgent = isAgent == 1
	return u, nil
}

func GetUserByID(id int64) (*models.User, error) {
	u := &models.User{}
	var isAgent int
	err := db.DB.QueryRow(
		`SELECT id, name, phone, COALESCE(email,''), password_hash, pin_hash, balance, is_agent, created_at FROM users WHERE id=?`,
		id,
	).Scan(&u.ID, &u.Name, &u.Phone, &u.Email, &u.PasswordHash, &u.PinHash, &u.Balance, &isAgent, &u.CreatedAt)
	if err != nil {
		return nil, err
	}
	u.IsAgent = isAgent == 1
	return u, nil
}
