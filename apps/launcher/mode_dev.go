//go:build !production && !server

package main

// launchMode marca o build de desenvolvimento (wails3 dev). A abertura dos
// apps fica bloqueada para não disputar porta com outro processo Wails.
const launchMode = "dev"
