package main

import (
	"embed"
	"io/fs"
)

//go:embed static
var staticEmbed embed.FS

//go:embed templates
var templatesEmbed embed.FS

//go:embed i18n
var i18nEmbed embed.FS

func staticFS() fs.FS {
	sub, _ := fs.Sub(staticEmbed, "static")
	return sub
}

func templatesFS() fs.FS {
	sub, _ := fs.Sub(templatesEmbed, "templates")
	return sub
}

func i18nFS() fs.FS {
	sub, _ := fs.Sub(i18nEmbed, "i18n")
	return sub
}
