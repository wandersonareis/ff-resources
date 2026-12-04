//go:build production && !server

package main

// launchMode marca o build de distribuição: é o único modo em que o launcher
// pode abrir spira.exe/pulse.exe.
const launchMode = "production"
