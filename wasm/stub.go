//go:build !js || !wasm
// +build !js !wasm

// This stub keeps "./..." builds working on non-wasm targets. The real bridge
// in main.go is built with GOOS=js GOARCH=wasm.
package main

func main() {}
