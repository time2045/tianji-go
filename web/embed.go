package web

import "embed"

//go:embed index.html admin.html favicon.svg manifest.json robots.txt css/* js/*
var FS embed.FS
