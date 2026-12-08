package lang

import (
	"errors"
	"io"
	"strings"
)

// maxLineLen caps one ahanna() answer, so input without newlines cannot
// grow memory forever.
const maxLineLen = 1 << 20

var errNoInput = errors.New("input ekak naha")

// lineReader reads ahanna() answers one byte at a time. It never reads past
// the newline that ends an answer, so input it did not use stays in the
// caller's reader.
type lineReader struct {
	r       io.Reader
	br      io.ByteReader
	started bool
	one     [1]byte
}

func newLineReader(r io.Reader) *lineReader {
	l := &lineReader{r: r}
	l.br, _ = r.(io.ByteReader)
	return l
}

func (l *lineReader) readByte() (c byte, err error) {
	// A typed nil reader, such as (*strings.Reader)(nil), panics when read.
	defer func() {
		if r := recover(); r != nil {
			c, err = 0, errNoInput
		}
	}()
	if l.br != nil {
		return l.br.ReadByte()
	}
	for range 100 {
		n, err := l.r.Read(l.one[:])
		if n == 1 {
			return l.one[0], nil
		}
		if err != nil {
			return 0, err
		}
	}
	return 0, io.ErrNoProgress
}

// readLine returns the next line without its line ending. ok is false once
// the input has run out.
func (l *lineReader) readLine() (line string, ok bool, err error) {
	var b strings.Builder
	read := false
	for {
		c, err := l.readByte()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return "", false, err
		}
		read = true
		if c == '\n' {
			break
		}
		if b.Len() >= maxLineLen {
			return "", false, errors.New("uththaraya godak digai (1 MiB ikmawuna)")
		}
		b.WriteByte(c)
	}
	if !read {
		return "", false, nil
	}
	line = strings.TrimSuffix(b.String(), "\r")
	if !l.started {
		// A UTF-8 byte order mark from Windows editors is not part of the answer.
		line = strings.TrimPrefix(line, "\uFEFF")
		l.started = true
	}
	return line, true, nil
}
