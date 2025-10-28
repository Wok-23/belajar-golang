package helpers

import (
	"fmt"
	"os"
	"time"

	"github.com/sirupsen/logrus"
)

// Logger adalah instance global dari logrus
var Logger = logrus.New()

func InitLogger() {
	// Buat timestamp untuk nama file log (YYYY-MM-DD.log)
	timestamp := time.Now().Format("2006-01-02")
	logFileName := fmt.Sprintf("log/app-%s.log", timestamp)

	// Buat folder log jika belum ada
	if _, err := os.Stat("log"); os.IsNotExist(err) {
		os.Mkdir("log", 0755)
	}

	// Buka file log dengan mode append
	file, err := os.OpenFile(logFileName, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err == nil {
		Logger.SetOutput(file)
	} else {
		Logger.SetOutput(os.Stdout) // Jika gagal, log ke terminal
	}

	// Gunakan format JSON dengan timestamp
	Logger.SetFormatter(&logrus.JSONFormatter{
		TimestampFormat: time.RFC3339,
	})

	// Atur level log (Debug, Info, Warn, Error, Fatal, Panic)
	Logger.SetLevel(logrus.DebugLevel)
}
