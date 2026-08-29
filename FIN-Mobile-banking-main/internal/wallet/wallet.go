package wallet

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"bkash/internal/auth"
	"bkash/internal/db"
	"bkash/internal/models"
)

var (
	ErrInsufficientBalance = errors.New("insufficient balance")
	ErrUserNotFound        = errors.New("user not found")
	ErrSameUser            = errors.New("cannot transfer to yourself")
	ErrMinAmount           = errors.New("minimum amount is ৳10")
)

const (
	SendMoneyFeeRate  = 0.0185 // 1.85%
	SendMoneyFeeMin   = 5.0
	CashOutFeeRate    = 0.018 // 1.8%
	RechargeMin       = 10.0
	AddMoneyFee       = 0.0 // free for demo
)

func GetBalance(userID int64) (float64, error) {
	var bal float64
	err := db.DB.QueryRow(`SELECT balance FROM users WHERE id=?`, userID).Scan(&bal)
	return bal, err
}

func SendMoney(fromID int64, toPhone string, amount float64, note string) (*models.Transaction, error) {
	if amount < 10 {
		return nil, ErrMinAmount
	}
	toUser, err := auth.GetUserByPhone(toPhone)
	if err != nil {
		return nil, ErrUserNotFound
	}
	if toUser.ID == fromID {
		return nil, ErrSameUser
	}

	fee := amount * SendMoneyFeeRate
	if fee < SendMoneyFeeMin {
		fee = SendMoneyFeeMin
	}
	total := amount + fee

	tx, err := db.DB.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var fromBal float64
	if err := tx.QueryRow(`SELECT balance FROM users WHERE id=? FOR UPDATE`, fromID).Scan(&fromBal); err != nil {
		// SQLite doesn't support FOR UPDATE, just query
		tx.QueryRow(`SELECT balance FROM users WHERE id=?`, fromID).Scan(&fromBal)
	}
	if fromBal < total {
		return nil, ErrInsufficientBalance
	}

	ref := auth.GenerateReference()

	if _, err := tx.Exec(`UPDATE users SET balance = balance - ? WHERE id=?`, total, fromID); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(`UPDATE users SET balance = balance + ? WHERE id=?`, amount, toUser.ID); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(
		`INSERT INTO transactions (reference, from_user_id, to_user_id, type, amount, fee, note) VALUES (?,?,?,?,?,?,?)`,
		ref, fromID, toUser.ID, "send_money", amount, fee, note,
	); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return &models.Transaction{
		Reference: ref,
		Type:      "send_money",
		Amount:    amount,
		Fee:       fee,
		ToName:    toUser.Name,
		CreatedAt: time.Now(),
	}, nil
}

func AddMoney(userID int64, amount float64) (*models.Transaction, error) {
	if amount < 10 {
		return nil, ErrMinAmount
	}
	ref := auth.GenerateReference()
	tx, err := db.DB.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(`UPDATE users SET balance = balance + ? WHERE id=?`, amount, userID); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(
		`INSERT INTO transactions (reference, to_user_id, type, amount, fee, note) VALUES (?,?,?,?,?,?)`,
		ref, userID, "add_money", amount, 0, "Add money from bank/card",
	); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &models.Transaction{Reference: ref, Type: "add_money", Amount: amount, Fee: 0, CreatedAt: time.Now()}, nil
}

func CashOut(fromID int64, agentPhone string, amount float64) (*models.Transaction, error) {
	if amount < 10 {
		return nil, ErrMinAmount
	}
	agent, err := auth.GetUserByPhone(agentPhone)
	if err != nil {
		return nil, fmt.Errorf("agent not found")
	}

	fee := amount * CashOutFeeRate
	total := amount + fee

	tx, err := db.DB.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var fromBal float64
	tx.QueryRow(`SELECT balance FROM users WHERE id=?`, fromID).Scan(&fromBal)
	if fromBal < total {
		return nil, ErrInsufficientBalance
	}

	ref := auth.GenerateReference()
	agentCommission := fee * 0.6

	if _, err := tx.Exec(`UPDATE users SET balance = balance - ? WHERE id=?`, total, fromID); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(`UPDATE users SET balance = balance + ? WHERE id=?`, agentCommission, agent.ID); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(
		`INSERT INTO transactions (reference, from_user_id, to_user_id, type, amount, fee, note) VALUES (?,?,?,?,?,?,?)`,
		ref, fromID, agent.ID, "cash_out", amount, fee, "Cash out via agent",
	); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &models.Transaction{Reference: ref, Type: "cash_out", Amount: amount, Fee: fee, ToName: agent.Name, CreatedAt: time.Now()}, nil
}

func MobileRecharge(fromID int64, number string, amount float64) (*models.Transaction, error) {
	if amount < RechargeMin {
		return nil, ErrMinAmount
	}

	tx, err := db.DB.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var fromBal float64
	tx.QueryRow(`SELECT balance FROM users WHERE id=?`, fromID).Scan(&fromBal)
	if fromBal < amount {
		return nil, ErrInsufficientBalance
	}

	ref := auth.GenerateReference()

	if _, err := tx.Exec(`UPDATE users SET balance = balance - ? WHERE id=?`, amount, fromID); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(
		`INSERT INTO transactions (reference, from_user_id, type, amount, fee, note) VALUES (?,?,?,?,?,?)`,
		ref, fromID, "recharge", amount, 0, "Mobile recharge: "+number,
	); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &models.Transaction{Reference: ref, Type: "recharge", Amount: amount, Fee: 0, Note: number, CreatedAt: time.Now()}, nil
}

func GetTransactions(userID int64, limit int) ([]models.Transaction, error) {
	rows, err := db.DB.Query(`
		SELECT t.id, t.reference, t.from_user_id, t.to_user_id,
			COALESCE(u1.name,''), COALESCE(u2.name,''),
			t.type, t.amount, t.fee, t.status, COALESCE(t.note,''), t.created_at
		FROM transactions t
		LEFT JOIN users u1 ON t.from_user_id = u1.id
		LEFT JOIN users u2 ON t.to_user_id = u2.id
		WHERE t.from_user_id=? OR t.to_user_id=?
		ORDER BY t.created_at DESC LIMIT ?
	`, userID, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var txs []models.Transaction
	for rows.Next() {
		var t models.Transaction
		var fromID, toID sql.NullInt64
		if err := rows.Scan(&t.ID, &t.Reference, &fromID, &toID, &t.FromName, &t.ToName, &t.Type, &t.Amount, &t.Fee, &t.Status, &t.Note, &t.CreatedAt); err != nil {
			continue
		}
		if fromID.Valid {
			t.FromUserID = &fromID.Int64
		}
		if toID.Valid {
			t.ToUserID = &toID.Int64
		}
		txs = append(txs, t)
	}
	return txs, nil
}
