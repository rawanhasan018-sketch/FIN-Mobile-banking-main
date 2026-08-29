package handlers

import (
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"strconv"
	"time"

	"bkash/internal/auth"
	"bkash/internal/db"
	mw "bkash/internal/middleware"
	"bkash/internal/wallet"
)

var tmpl *template.Template

func InitTemplates(t *template.Template) {
	tmpl = t
}

func render(w http.ResponseWriter, name string, data interface{}) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tmpl.ExecuteTemplate(w, name, data); err != nil {
		http.Error(w, err.Error(), 500)
	}
}

func jsonErr(w http.ResponseWriter, msg string, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

func jsonOK(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

// ─── Pages ───────────────────────────────────────────────────────────────────

func Home(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
}

func LoginPage(w http.ResponseWriter, r *http.Request) {
	render(w, "login.html", nil)
}

func RegisterPage(w http.ResponseWriter, r *http.Request) {
	render(w, "register.html", nil)
}

func Dashboard(w http.ResponseWriter, r *http.Request) {
	uid := mw.GetUserID(r)
	user, err := auth.GetUserByID(uid)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	txs, _ := wallet.GetTransactions(uid, 10)
	render(w, "dashboard.html", map[string]interface{}{
		"User":         user,
		"Transactions": txs,
		"Active":       "dashboard",
	})
}

func SendMoneyPage(w http.ResponseWriter, r *http.Request) {
	uid := mw.GetUserID(r); user, _ := auth.GetUserByID(uid)
	render(w, "send_money.html", map[string]interface{}{"Active":"send","User":user})
}
func AddMoneyPage(w http.ResponseWriter, r *http.Request) {
	uid := mw.GetUserID(r); user, _ := auth.GetUserByID(uid)
	render(w, "add_money.html", map[string]interface{}{"Active":"add","User":user})
}
func CashOutPage(w http.ResponseWriter, r *http.Request) {
	uid := mw.GetUserID(r); user, _ := auth.GetUserByID(uid)
	render(w, "cash_out.html", map[string]interface{}{"Active":"cashout","User":user})
}
func RechargePage(w http.ResponseWriter, r *http.Request) {
	uid := mw.GetUserID(r); user, _ := auth.GetUserByID(uid)
	render(w, "recharge.html", map[string]interface{}{"Active":"recharge","User":user})
}

func HistoryPage(w http.ResponseWriter, r *http.Request) {
	uid := mw.GetUserID(r)
	user, _ := auth.GetUserByID(uid)
	txs, _ := wallet.GetTransactions(uid, 50)
	render(w, "history.html", map[string]interface{}{
		"User":         user,
		"Transactions": txs,
		"Active":       "dashboard",
	})
}

func ProfilePage(w http.ResponseWriter, r *http.Request) {
	uid := mw.GetUserID(r)
	user, _ := auth.GetUserByID(uid)
	render(w, "profile.html", map[string]interface{}{"User": user, "Active": "profile"})
}

// ─── API ─────────────────────────────────────────────────────────────────────

func Register(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name     string `json:"name"`
		Phone    string `json:"phone"`
		Email    string `json:"email"`
		Password string `json:"password"`
		PIN      string `json:"pin"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		jsonErr(w, "invalid request", 400)
		return
	}
	if body.Name == "" || body.Phone == "" || body.Password == "" || body.PIN == "" {
		jsonErr(w, "all fields required", 400)
		return
	}
	if len(body.PIN) != 5 {
		jsonErr(w, "PIN must be 5 digits", 400)
		return
	}

	pwHash := auth.HashPassword(body.Password)
	pinHash := auth.HashPIN(body.PIN)

	_, err := db.DB.Exec(
		`INSERT INTO users (name, phone, email, password_hash, pin_hash, balance) VALUES (?,?,?,?,?,?)`,
		body.Name, body.Phone, body.Email, pwHash, pinHash, 500.0, // Start with 500 taka demo balance
	)
	if err != nil {
		jsonErr(w, "phone already registered or error: "+err.Error(), 400)
		return
	}
	jsonOK(w, map[string]string{"message": "registered successfully"})
}

func Login(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Phone    string `json:"phone"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		jsonErr(w, "invalid request", 400)
		return
	}
	user, err := auth.GetUserByPhone(body.Phone)
	if err != nil || !auth.CheckPassword(body.Password, user.PasswordHash) {
		jsonErr(w, "invalid phone or password", 401)
		return
	}
	mw.SetSession(w, r, user.ID)
	jsonOK(w, map[string]string{"redirect": "/dashboard"})
}

func Logout(w http.ResponseWriter, r *http.Request) {
	mw.ClearSession(w, r)
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func APIBalance(w http.ResponseWriter, r *http.Request) {
	uid := mw.GetUserID(r)
	bal, err := wallet.GetBalance(uid)
	if err != nil {
		jsonErr(w, "error", 500)
		return
	}
	jsonOK(w, map[string]float64{"balance": bal})
}

func APISendMoney(w http.ResponseWriter, r *http.Request) {
	uid := mw.GetUserID(r)
	var body struct {
		ToPhone string  `json:"to_phone"`
		Amount  float64 `json:"amount"`
		PIN     string  `json:"pin"`
		Note    string  `json:"note"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		jsonErr(w, "invalid request", 400)
		return
	}
	user, _ := auth.GetUserByID(uid)
	if !auth.CheckPIN(body.PIN, user.PinHash) {
		jsonErr(w, "incorrect PIN", 401)
		return
	}
	tx, err := wallet.SendMoney(uid, body.ToPhone, body.Amount, body.Note)
	if err != nil {
		jsonErr(w, err.Error(), 400)
		return
	}
	jsonOK(w, map[string]interface{}{
		"message":   "Money sent successfully!",
		"reference": tx.Reference,
		"amount":    tx.Amount,
		"fee":       tx.Fee,
		"to":        tx.ToName,
	})
}

func APIAddMoney(w http.ResponseWriter, r *http.Request) {
	uid := mw.GetUserID(r)
	var body struct {
		Amount float64 `json:"amount"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		jsonErr(w, "invalid request", 400)
		return
	}
	tx, err := wallet.AddMoney(uid, body.Amount)
	if err != nil {
		jsonErr(w, err.Error(), 400)
		return
	}
	jsonOK(w, map[string]interface{}{
		"message":   "Money added successfully!",
		"reference": tx.Reference,
		"amount":    tx.Amount,
	})
}

func APICashOut(w http.ResponseWriter, r *http.Request) {
	uid := mw.GetUserID(r)
	var body struct {
		AgentPhone string  `json:"agent_phone"`
		Amount     float64 `json:"amount"`
		PIN        string  `json:"pin"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		jsonErr(w, "invalid request", 400)
		return
	}
	user, _ := auth.GetUserByID(uid)
	if !auth.CheckPIN(body.PIN, user.PinHash) {
		jsonErr(w, "incorrect PIN", 401)
		return
	}
	tx, err := wallet.CashOut(uid, body.AgentPhone, body.Amount)
	if err != nil {
		jsonErr(w, err.Error(), 400)
		return
	}
	jsonOK(w, map[string]interface{}{
		"message":   "Cash out successful!",
		"reference": tx.Reference,
		"amount":    tx.Amount,
		"fee":       tx.Fee,
	})
}

func APIRecharge(w http.ResponseWriter, r *http.Request) {
	uid := mw.GetUserID(r)
	var body struct {
		Number string  `json:"number"`
		Amount float64 `json:"amount"`
		PIN    string  `json:"pin"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		jsonErr(w, "invalid request", 400)
		return
	}
	user, _ := auth.GetUserByID(uid)
	if !auth.CheckPIN(body.PIN, user.PinHash) {
		jsonErr(w, "incorrect PIN", 401)
		return
	}
	tx, err := wallet.MobileRecharge(uid, body.Number, body.Amount)
	if err != nil {
		jsonErr(w, err.Error(), 400)
		return
	}
	jsonOK(w, map[string]interface{}{
		"message":   fmt.Sprintf("৳%.0f recharged to %s!", tx.Amount, body.Number),
		"reference": tx.Reference,
	})
}

func APITransactions(w http.ResponseWriter, r *http.Request) {
	uid := mw.GetUserID(r)
	limitStr := r.URL.Query().Get("limit")
	limit := 20
	if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
		limit = l
	}
	txs, err := wallet.GetTransactions(uid, limit)
	if err != nil {
		jsonErr(w, "error", 500)
		return
	}
	jsonOK(w, txs)
}

func APIGenOTP(w http.ResponseWriter, r *http.Request) {
	var body struct{ Phone string `json:"phone"` }
	json.NewDecoder(r.Body).Decode(&body)
	otp := auth.GenerateOTP()
	auth.SaveOTP(body.Phone, otp)
	// In production, send via SMS. For demo, return it.
	jsonOK(w, map[string]string{"otp": otp, "message": "OTP sent (demo: shown here)"})
}

func APIMe(w http.ResponseWriter, r *http.Request) {
	uid := mw.GetUserID(r)
	user, err := auth.GetUserByID(uid)
	if err != nil {
		jsonErr(w, "not found", 404)
		return
	}
	jsonOK(w, map[string]interface{}{
		"id":      user.ID,
		"name":    user.Name,
		"phone":   user.Phone,
		"balance": user.Balance,
		"joined":  user.CreatedAt.Format(time.RFC3339),
	})
}
