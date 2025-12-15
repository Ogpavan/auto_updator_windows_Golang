package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"
)

const (
	localVersionFile = "version.txt"

	appBinary        = "main_app.exe"
	oldBinary        = "main_app_old.exe"
	tempBinary       = "main_app_new.exe"

	serverVersionURL = "http://localhost:8000/version.txt"
	serverBinaryURL  = "http://localhost:8000/main_app.exe"
	progressFile     = "update_progress.txt" // <-- add this line
)

func main() {
	if len(os.Args) < 2 || os.Args[1] != "--check" {
		return
	}

	localVersion := readLocalVersion()
	serverVersion := readRemoteVersion()

	if localVersion == serverVersion || serverVersion == "" {
		fmt.Println("No update available")
		return
	}

	fmt.Println("Downloading update...")

	err := downloadFile(serverBinaryURL, tempBinary)
	if err != nil {
		fmt.Println("Download failed:", err)
		return
	}

	// Only proceed if new binary exists
	if _, err := os.Stat(tempBinary); err != nil {
		fmt.Println("Update not ready, keeping app running")
		return
	}

	fmt.Println("Update ready, closing main app to apply update")

	// Find and kill the main app process
	killMainAppProcess()

	// Wait for the OS to release the file lock
	waitForAppToExit(appBinary)

	// Replace the old binary with the new one
	os.Remove(appBinary)
	os.Rename(tempBinary, appBinary)

	os.WriteFile(localVersionFile, []byte(serverVersion), 0644)

	os.Remove(progressFile) // clean up progress file

	startApp()
}

func readLocalVersion() string {
	data, err := os.ReadFile(localVersionFile)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}

func readRemoteVersion() string {
	resp, err := http.Get(serverVersionURL)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	return strings.TrimSpace(string(body))
}

func downloadFile(url, path string) error {
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	out, err := os.Create(path)
	if err != nil {
		return err
	}
	defer out.Close()

	size := resp.ContentLength
	if size <= 0 {
		// fallback to normal copy if size unknown
		_, err = io.Copy(out, resp.Body)
		return err
	}

	var downloaded int64 = 0
	buf := make([]byte, 32*1024)
	for {
		nr, er := resp.Body.Read(buf)
		if nr > 0 {
			nw, ew := out.Write(buf[0:nr])
			if nw > 0 {
				downloaded += int64(nw)
				percent := float64(downloaded) / float64(size) * 100
				fmt.Printf("\rDownloading: %.1f%%", percent)
				// Write progress to file
				os.WriteFile(progressFile, []byte(fmt.Sprintf("%.1f", percent)), 0644)
			}
			if ew != nil {
				return ew
			}
			if nr != nw {
				return io.ErrShortWrite
			}
		}
		if er != nil {
			if er == io.EOF {
				break
			}
			return er
		}
	}
	fmt.Println("\rDownloading: 100.0%")
	os.WriteFile(progressFile, []byte("100.0"), 0644)
	return nil
}

func startApp() {
	dir, _ := os.Getwd()
	cmd := exec.Command(appBinary)
	cmd.Dir = dir
	err := cmd.Start()
	if err != nil {
		fmt.Println("Failed to relaunch main app:", err)
	} else {
		fmt.Println("Main app relaunched.")
	}
}

func killMainAppProcess() {
	out, err := exec.Command("tasklist").Output()
	if err != nil {
		fmt.Println("Failed to list processes:", err)
		return
	}
	lines := strings.Split(string(out), "\n")
	for _, line := range lines {
		if strings.Contains(line, appBinary) {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				pid := fields[1]
				exec.Command("taskkill", "/F", "/PID", pid).Run()
				fmt.Println("Killed main app process with PID", pid)
			}
		}
	}
}

// Add this helper function:
func waitForAppToExit(binary string) {
	for i := 0; i < 20; i++ { // wait up to 4 seconds
		if !isProcessRunning(binary) {
			return
		}
		time.Sleep(200 * time.Millisecond)
	}
}

func isProcessRunning(binary string) bool {
	out, err := exec.Command("tasklist").Output()
	if err != nil {
		return false
	}
	lines := strings.Split(string(out), "\n")
	for _, line := range lines {
		if strings.Contains(line, binary) {
			return true
		}
	}
	return false
}
