//go:build windows

package main

func processExists(pid int) bool {
	return false
}
