package db

import "embed"

// InitFS embeds the dialect-specific SQL initialization scripts.
//
//go:embed init/*
var InitFS embed.FS
