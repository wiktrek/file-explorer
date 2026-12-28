package preview

import (
	"bytes"
	"io"
	"os"
	"unicode/utf8"
)

func ReadText(path string, limit int64) (text string, isText bool, size int64, err error) {
	f, err := os.Open(path)
	if err != nil {
		return "", false, 0, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return "", false, 0, err
	}
	data, err := io.ReadAll(io.LimitReader(f, limit))
	if err != nil {
		return "", false, info.Size(), err
	}
	return string(data), LooksLikeText(data), info.Size(), nil
}

func LooksLikeText(data []byte) bool {
	if bytes.IndexByte(data, 0) != -1 {
		return false
	}
	// the read limit can cut a multi byte rune in half
	for i := 0; i < 3 && len(data) > 0 && !utf8.Valid(data); i++ {
		data = data[:len(data)-1]
	}
	return utf8.Valid(data)
}
