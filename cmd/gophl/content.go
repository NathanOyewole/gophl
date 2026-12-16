package main

import "embed"

// content embeds the original Go by Example lesson files so gophl works
// completely offline.
//
//go:embed content
var content embed.FS
