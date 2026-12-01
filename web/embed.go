package web

import "embed"

//go:embed index.html admin.html favicon.svg og-cover.svg manifest.json robots.txt css/* js/*
var FS embed.FS
