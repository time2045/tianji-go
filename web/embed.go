package web

import "embed"

//go:embed index.html admin.html favicon.svg css/* js/*
var FS embed.FS
