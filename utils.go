package main

import "os"

func FileExists(filePath string) bool {
	_, err := os.Stat(filePath)
	if err != nil {
		return false
	} else {
		return true
	}
}
