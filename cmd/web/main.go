package main

import (
	"crypto/tls"
	"encoding/gob"
	"flag"
	"fmt"
	"github.com/alexedwards/scs/postgresstore"
	"github.com/alexedwards/scs/v2"
	"github.com/go-playground/form/v4"
	"github.com/joho/godotenv"
	"github.com/ntiGideon/ent"
	"github.com/ntiGideon/internal/auth"
	"github.com/ntiGideon/internal/models"
	"html/template"
	"log"
	"log/slog"
	"net/http"
	"os"
	"time"
)

type application struct {
	logger          *slog.Logger
	templateCache   map[string]*template.Template
	sessionManager  *scs.SessionManager
	formDecoder     *form.Decoder
	db              *ent.Client
	userClient      *models.UserModel
	linkClient      *models.LinkModel
	customizeClient *models.CustomizeModel
	analyticsClient *models.AnalyticsModel
	settingsClient  *models.SettingsModel
	//emailHelper    *models.EmailHelper
}

func main() {
	gob.Register(map[string]interface{}{})

	err := godotenv.Load(".env")
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8090"
	}

	// google oauth
	auth.InitGoogleOAuth()

	logger := slog.New(NewColoredHandler(os.Stdout, &slog.HandlerOptions{
		Level:     slog.LevelDebug,
		AddSource: true,
	}))

	// postgres database connection
	connectionString := fmt.Sprintf("host=%v port=%v user=%v dbname=%s password=%s sslmode=%v", os.Getenv("DB_HOST"), os.Getenv("DB_PORT"), os.Getenv("DB_USER"), os.Getenv("DB_NAME"), os.Getenv("DB_PASS"), os.Getenv("DB_SSL_MODE"))
	dbString := flag.String("dsn", connectionString, "database connection string")
	flag.Parse()
	db, err := connectDB(*dbString)
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}
	dbDriver, err := OpenDriver(connectionString)
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}

	templateCache, err := newTemplateCache()
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}

	formDecode := form.NewDecoder()

	// session manager
	sessionManager := scs.New()
	sessionManager.Lifetime = 24 * time.Hour
	sessionManager.Cookie.Secure = true
	sessionManager.Cookie.Persist = false
	sessionManager.Store = postgresstore.New(dbDriver)

	// initialize email helper
	//emailHelper, err := email.NewEmailHelper()
	if err != nil {
		logger.Error("couldn't initialize email helper", "error", err.Error())
		os.Exit(1)
	}

	app := application{
		logger:          logger,
		templateCache:   templateCache,
		formDecoder:     formDecode,
		db:              db,
		sessionManager:  sessionManager,
		userClient:      &models.UserModel{DB: db},
		linkClient:      &models.LinkModel{DB: db},
		customizeClient: &models.CustomizeModel{DB: db},
		analyticsClient: &models.AnalyticsModel{DB: db},
		settingsClient:  &models.SettingsModel{DB: db},
		//emailHelper:    &emailHelper,
	}

	tlsConfig := &tls.Config{
		CurvePreferences: []tls.CurveID{tls.X25519, tls.CurveP256},
	}

	server := &http.Server{
		Addr:         ":" + port,
		Handler:      app.routes(),
		ErrorLog:     slog.NewLogLogger(logger.Handler(), slog.LevelError),
		TLSConfig:    tlsConfig,
		IdleTimeout:  time.Minute,
		ReadTimeout:  5 * time.Minute,
		WriteTimeout: 5 * time.Minute,
	}

	logger.Info("Starting server on port", "addr", port)
	err = server.ListenAndServe()
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}
}
