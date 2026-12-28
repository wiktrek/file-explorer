package archive

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"context"
	"io"
	"os"
	"strings"
)

func Walk(ctx context.Context, path string, visit func(string, os.FileMode, io.Reader) error) error {
	lower := strings.ToLower(path)
	if strings.HasSuffix(lower, ".zip") {
		z, e := zip.OpenReader(path)
		if e != nil {
			return e
		}
		defer z.Close()
		for _, f := range z.File {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			r, e := f.Open()
			if e != nil {
				return e
			}
			e = visit(f.Name, f.Mode(), r)
			r.Close()
			if e != nil {
				return e
			}
		}
		return nil
	}
	f, e := os.Open(path)
	if e != nil {
		return e
	}
	defer f.Close()
	var r io.Reader = f
	if strings.HasSuffix(lower, ".gz") || strings.HasSuffix(lower, ".tgz") {
		g, e := gzip.NewReader(f)
		if e != nil {
			return e
		}
		defer g.Close()
		r = g
	}
	tr := tar.NewReader(r)
	for {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		h, e := tr.Next()
		if e == io.EOF {
			return nil
		}
		if e != nil {
			return e
		}
		if e = visit(h.Name, h.FileInfo().Mode(), tr); e != nil {
			return e
		}
	}
}
