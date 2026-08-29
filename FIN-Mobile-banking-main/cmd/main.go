package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"bkash/internal/db"
	"bkash/internal/handlers"
	mw "bkash/internal/middleware"
	"github.com/gorilla/mux"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "./bkash.db"
	}

	db.Init(dbPath)

	// Load templates
	funcMap := template.FuncMap{
		"formatMoney": func(f float64) string { return fmt.Sprintf("৳%.2f", f) },
		"formatDate": func(t time.Time) string { return t.Format("02 Jan 2006, 3:04 PM") },
		"txIcon": func(typ string) string {
			switch typ {
			case "send_money":  return "↗"
			case "add_money":   return "↙"
			case "cash_out":    return "🏧"
			case "recharge":    return "📱"
			default:            return "💳"
			}
		},
		"txColor": func(typ string) string {
			switch typ {
			case "add_money": return "green"
			case "send_money", "cash_out", "recharge": return "red"
			default: return "gray"
			}
		},
		"upper": strings.ToUpper,
		"add": func(a, b float64) float64 { return a + b },
	}

	webDir := "./web"
	if _, err := os.Stat(webDir); os.IsNotExist(err) {
		webDir = filepath.Join(filepath.Dir(os.Args[0]), "../web")
	}

	tmpl, err := template.New("").Funcs(funcMap).ParseGlob(filepath.Join(webDir, "templates/*.html"))
	if err != nil {
		log.Fatal("templates:", err)
	}
	handlers.InitTemplates(tmpl)

	r := mux.NewRouter()

	// Static files
	r.PathPrefix("/static/").Handler(http.StripPrefix("/static/", http.FileServer(http.Dir(filepath.Join(webDir, "static")))))

	// Public
	r.HandleFunc("/", handlers.Home).Methods("GET")
	r.HandleFunc("/login", handlers.LoginPage).Methods("GET")
	r.HandleFunc("/register", handlers.RegisterPage).Methods("GET")
	r.HandleFunc("/api/auth/register", handlers.Register).Methods("POST")
	r.HandleFunc("/api/auth/login", handlers.Login).Methods("POST")
	r.HandleFunc("/api/auth/otp", handlers.APIGenOTP).Methods("POST")

	// Protected pages
	protected := r.NewRoute().Subrouter()
	protected.Use(mw.RequireAuth)
	protected.HandleFunc("/dashboard", handlers.Dashboard).Methods("GET")
	protected.HandleFunc("/send-money", handlers.SendMoneyPage).Methods("GET")
	protected.HandleFunc("/add-money", handlers.AddMoneyPage).Methods("GET")
	protected.HandleFunc("/cash-out", handlers.CashOutPage).Methods("GET")
	protected.HandleFunc("/recharge", handlers.RechargePage).Methods("GET")
	protected.HandleFunc("/history", handlers.HistoryPage).Methods("GET")
	protected.HandleFunc("/profile", handlers.ProfilePage).Methods("GET")
	protected.HandleFunc("/logout", handlers.Logout).Methods("GET")

	// Protected API
	protected.HandleFunc("/api/me", handlers.APIMe).Methods("GET")
	protected.HandleFunc("/api/balance", handlers.APIBalance).Methods("GET")
	protected.HandleFunc("/api/send-money", handlers.APISendMoney).Methods("POST")
	protected.HandleFunc("/api/add-money", handlers.APIAddMoney).Methods("POST")
	protected.HandleFunc("/api/cash-out", handlers.APICashOut).Methods("POST")
	protected.HandleFunc("/api/recharge", handlers.APIRecharge).Methods("POST")
	protected.HandleFunc("/api/transactions", handlers.APITransactions).Methods("GET")

	log.Printf("🚀 bKash server running at http://localhost:%s", port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}
