package archive

import (
	"fmt"
	"io"
)

type Budget struct {
	bytes   int64
	entries int
}

func EntryLimit(n int) int {
	if n <= 0 {
		return 100000
	}
	return n
}
func NewBudget(bytes int64, entries int, free int64) *Budget {
	if bytes <= 0 {
		bytes = 4 << 30
	}
	if free >= 0 {
		bytes = min(bytes, free)
	}
	return &Budget{bytes, EntryLimit(entries)}
}
func (b *Budget) Entry() error {
	if b.entries <= 0 {
		return fmt.Errorf("archive entry limit exceeded")
	}
	b.entries--
	return nil
}
func (b *Budget) Copy(w io.Writer, r io.Reader) error {
	n, err := io.Copy(w, io.LimitReader(r, b.bytes))
	b.bytes -= n
	if err != nil {
		return err
	}
	var extra [1]byte
	if _, err = io.ReadFull(r, extra[:]); err == io.EOF {
		return nil
	}
	if err != nil {
		return err
	}
	return fmt.Errorf("archive exceeds extraction limit or available disk space")
}
