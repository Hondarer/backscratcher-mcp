package tools

import "io/fs"

// duStatOf reports nothing on Windows: file lengths are counted and hard links are not told apart.
func duStatOf(fs.FileInfo) duStat { return duStat{} }
