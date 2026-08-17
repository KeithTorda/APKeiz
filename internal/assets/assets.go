package assets

import "embed"

//go:embed static/*
var StaticFS embed.FS

//go:embed keystore/debug.keystore
var DebugKeystore []byte
