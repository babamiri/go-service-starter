package main

import (
	"crypto/md5"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func helloHandler(w http.ResponseWriter, r *http.Request) {
	// #region agent log
	func() {
		os.MkdirAll(".cursor", 0755)
		logFile, err := os.OpenFile(".cursor/debug.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err == nil {
			defer logFile.Close()
			wd, _ := os.Getwd()
			mainPath := filepath.Join(wd, "main.go")
			mainFile, _ := os.Open(mainPath)
			hash := md5.New()
			if mainFile != nil {
				io.Copy(hash, mainFile)
				mainFile.Close()
			}
			hashSum := fmt.Sprintf("%x", hash.Sum(nil))
			logData := fmt.Sprintf(`{"sessionId":"debug-session","runId":"run1","hypothesisId":"A","location":"main.go:14","message":"Handler called - checking source file","data":{"workingDir":"%s","mainPath":"%s","fileHash":"%s","responseText":"Hello LIVE 1s3"},"timestamp":%d}`+"\n", wd, mainPath, hashSum, time.Now().UnixMilli())
			logFile.WriteString(logData)
		}
	}()
	// #endregion agent log
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	responseText := "Hello LIVE s3pنن"
	// #region agent log
	func() {
		logFile, _ := os.OpenFile(".cursor/debug.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if logFile != nil {
			defer logFile.Close()
			logData := fmt.Sprintf(`{"sessionId":"debug-session","runId":"run1","hypothesisId":"C","location":"main.go:49","message":"Handler sending response","data":{"responseText":"%s"},"timestamp":%d}`+"\n", responseText, time.Now().UnixMilli())
			logFile.WriteString(logData)
		}
	}()
	// #endregion agent log
	fmt.Fprintln(w, responseText)
}
