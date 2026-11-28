package web

import "embed"

//go:embed index.html admin.html css/* js/*
var FS embed.FS
