//go:build !embedwords

package main

import (
	"io/fs"
	"os"
)

func openWords() (fs.File, error) {
	return os.Open("/usr/share/dict/words")
}
