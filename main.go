package main

import (
	_ "embed"
	"fyne.io/fyne/v2"
)

//go:embed icon.png
var iconData []byte

var appIcon = fyne.NewStaticResource("icon", iconData)

//go:generate goversioninfo versioninfo.json

func main() {
	runGUI()
}