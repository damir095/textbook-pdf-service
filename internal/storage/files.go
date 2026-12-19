package storage

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"textbook/internal/models"
)

type Files struct {
	Directory string
}

func (f Files) Save(ctx context.Context, id string, pdf []byte) (string, int32, error) {
	temporary, err := os.CreateTemp(f.Directory, "upload-*.pdf")
	if err != nil {
		return "", 0, err
	}
	defer os.Remove(temporary.Name())
	_, writeErr := temporary.Write(pdf)
	closeErr := temporary.Close()
	if err := errors.Join(writeErr, closeErr); err != nil {
		return "", 0, err
	}
	pages, err := countPages(ctx, temporary.Name())
	if err != nil || pages < 1 {
		if ctx.Err() != nil {
			return "", 0, ctx.Err()
		}
		return "", 0, fmt.Errorf("%w (%v)", models.ErrInvalidPDF, err)
	}
	name := id + ".pdf"
	if err := os.Link(temporary.Name(), filepath.Join(f.Directory, name)); err != nil && !errors.Is(err, os.ErrExist) {
		return "", 0, err
	}
	return name, pages, nil
}

func (f Files) Read(ctx context.Context, id string) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return os.ReadFile(filepath.Join(f.Directory, id+".pdf"))
}

func countPages(ctx context.Context, path string) (int32, error) {
	cmd := exec.CommandContext(ctx, "pdfinfo", path)
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	out, err := cmd.Output()
	if err != nil {
		return 0, err
	}
	for _, line := range strings.Split(string(out), "\n") {
		key, value, ok := strings.Cut(line, ":")
		if ok && key == "Pages" {
			count, err := strconv.ParseInt(strings.TrimSpace(value), 10, 32)
			return int32(count), err
		}
	}
	return 0, errors.New("pdfinfo did not return page count")
}
