package main

import (
	"crypto/md5"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

func main() {
	// #region agent log
	func() {
		os.MkdirAll(".cursor", 0755)
		logFile, err := os.OpenFile(".cursor/debug.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err == nil {
			defer logFile.Close()
			wd, _ := os.Getwd()
			exePath, _ := os.Executable()
			mainPath := filepath.Join(wd, "main.go")
			mainFile, _ := os.Open(mainPath)
			hash := md5.New()
			var fileContent string
			if mainFile != nil {
				content, _ := io.ReadAll(mainFile)
				fileContent = string(content)
				mainFile.Seek(0, 0)
				io.Copy(hash, mainFile)
				mainFile.Close()
			}
			hashSum := fmt.Sprintf("%x", hash.Sum(nil))
			// Check if tmp/app exists and get its info
			tmpAppPath := filepath.Join(wd, "tmp", "app")
			tmpAppInfo, _ := os.Stat(tmpAppPath)
			var tmpAppSize int64
			var tmpAppModTime int64
			if tmpAppInfo != nil {
				tmpAppSize = tmpAppInfo.Size()
				tmpAppModTime = tmpAppInfo.ModTime().UnixMilli()
			}
			logData := fmt.Sprintf(`{"sessionId":"debug-session","runId":"run1","hypothesisId":"B","location":"main.go:52","message":"Main startup - checking paths","data":{"workingDir":"%s","exePath":"%s","mainPath":"%s","fileHash":"%s","tmpAppPath":"%s","tmpAppSize":%d,"tmpAppModTime":%d,"fileLen":%d,"buildMarker":"BUILD MARKER 123"},"timestamp":%d}`+"\n", wd, exePath, mainPath, hashSum, tmpAppPath, tmpAppSize, tmpAppModTime, len(fileContent), time.Now().UnixMilli())
			logFile.WriteString(logData)
		}
	}()
	// #endregion agent log
	port := os.Getenv("PORT")
	if port == "" {
		port = "8090"
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/hello", helloHandler)

	log.Println("BUILD MARKER 123")
	log.Printf("listening on http://localhost:%s", port)

	log.Fatal(http.ListenAndServe(":"+port, mux))
}
