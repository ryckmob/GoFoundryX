package database

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

var DB *sql.DB

func writeDBLog(msg string) {
	exe, err := os.Executable()
	if err != nil {
		return
	}

	dir := filepath.Dir(exe)
	logPath := filepath.Join(dir, "database_backend.log")

	f, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return
	}
	defer f.Close()

	_, _ = f.WriteString(
		time.Now().Format("2006-01-02 15:04:05") +
			" | " + msg + "\n",
	)
}

func logAndReturn(err error) error {
	writeDBLog("ERRO: " + err.Error())
	return err
}

func Connect() error {
	usuario := "root"
	senha := ""
	host := "127.0.0.1"
	porta := "3306"
	banco := "dawn_lotus"

	if host == "" {
		return logAndReturn(errors.New("DB_HOST vazio"))
	}
	if porta == "" {
		return logAndReturn(errors.New("DB_PORT vazio"))
	}
	if usuario == "" {
		return logAndReturn(errors.New("DB_USER vazio"))
	}
	if banco == "" {
		return logAndReturn(errors.New("DB_NAME vazio"))
	}

	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?parseTime=true",
		usuario,
		senha,
		host,
		porta,
		banco,
	)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return logAndReturn(err)
	}

	if err = db.Ping(); err != nil {
		return logAndReturn(err)
	}

	DB = db
	return nil
}
