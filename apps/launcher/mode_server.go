//go:build server

package main

// launchMode marca o build server (HTTP, sem GUI). A abertura dos apps fica
// bloqueada para não disputar porta com outro processo Wails.
const launchMode = "server"
