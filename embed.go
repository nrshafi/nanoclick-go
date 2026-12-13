package main

import "embed"

//go:embed all:frontend/dist
var frontendAssets embed.FS

//go:embed assets/appicon.png
var appIcon []byte

//go:embed assets/trayicon.png
var trayIcon []byte
