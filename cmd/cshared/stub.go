//go:build !cgo
// +build !cgo

// This stub keeps "./..." builds working when cgo is disabled. The real
// C-shared bridge lives in main.go and is only compiled with CGO_ENABLED=1.
package main

func main() {}
