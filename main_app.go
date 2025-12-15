package main

import (
	"fmt"
	"os"
	"os/exec"
	// "syscall"
	"time"
)

func main() {
	version := readVersion()
	fmt.Printf("Main App v%s running\n", version)

	// Run update check in background
	go checkForUpdate()

	// Show update progress in background
	go showUpdateProgress()

	// Simulate real app work
	for {
		fmt.Println("App working...")
		time.Sleep(3 * time.Second)
	}
}

func readVersion() string {
	data, err := os.ReadFile("version.txt")
	if err != nil {
		return "unknown"
	}
	return string(data)
}

func checkForUpdate() {
	time.Sleep(5 * time.Second)
	fmt.Println("Checking for updates...")

	exePath, err := os.Executable()
	if err != nil {
		fmt.Println("Failed to get executable path:", err)
		return
	}
	dir := getDir(exePath)
	updaterPath := dir + string(os.PathSeparator) + "updater.exe"

	cmd := exec.Command(updaterPath, "--check")
	cmd.Dir = dir
	// Do NOT set CREATE_NEW_CONSOLE here!
	if err := cmd.Start(); err != nil {
		fmt.Println("Failed to start updater:", err)
	}
}

func getDir(path string) string {
	i := len(path) - 1
	for ; i >= 0; i-- {
		if path[i] == '\\' || path[i] == '/' {
			break
		}
	}
	return path[:i]
}

func showUpdateProgress() {
	progressFile := "update_progress.txt"
	var lastProgress string
	for {
		time.Sleep(1 * time.Second)
		data, err := os.ReadFile(progressFile)
		if err == nil {
			progress := string(data)
			if progress != lastProgress {
				fmt.Printf("Update downloading: %s%%\n", progress)
				lastProgress = progress
			}
		}
	}
}
