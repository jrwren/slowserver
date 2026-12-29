//go:build embedwords

package main

import (
	"embed"
	"io/fs"
)

//go:embed words
var wordList embed.FS

func openWords() (fs.File, error) {
	return wordList.Open("words")
}
