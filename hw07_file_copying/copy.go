package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

var (
	ErrUnsupportedFile       = errors.New("unsupported file")
	ErrOffsetExceedsFileSize = errors.New("offset exceeds file size")
	ErrNegativeOffset        = errors.New("offset must be non-negative")
	ErrNegativeLimit         = errors.New("limit must be non-negative")
	ErrSameFile              = errors.New("source and destination are the same file")
)

func Copy(fromPath, toPath string, offset, limit int64) error {
	if offset < 0 {
		return ErrNegativeOffset
	}

	if limit < 0 {
		return ErrNegativeLimit
	}

	// Check the file type before opening it, since opening a FIFO can block.
	info, err := os.Stat(fromPath)
	if err != nil {
		return err
	}

	if !info.Mode().IsRegular() {
		return ErrUnsupportedFile
	}

	source, err := os.Open(fromPath)
	if err != nil {
		return err
	}

	defer func() {
		_ = source.Close()
	}()

	info, err = source.Stat()
	if err != nil {
		return err
	}

	if offset > info.Size() {
		return ErrOffsetExceedsFileSize
	}

	if _, err := source.Seek(offset, io.SeekStart); err != nil {
		return err
	}

	size := info.Size() - offset
	if limit > 0 {
		size = min(size, limit)
	}

	return copyWithProgress(source, info, toPath, size)
}

func copyWithProgress(source *os.File, sourceInfo os.FileInfo, toPath string, size int64) error {
	target, err := os.OpenFile(toPath, os.O_WRONLY|os.O_CREATE, 0o600)
	if err != nil {
		return err
	}

	targetInfo, err := target.Stat()
	if err != nil {
		return errors.Join(err, target.Close())
	}

	if os.SameFile(sourceInfo, targetInfo) {
		return errors.Join(ErrSameFile, target.Close())
	}

	if err := target.Truncate(0); err != nil {
		return errors.Join(err, target.Close())
	}

	progress := progressWriter{target: target, output: os.Stdout, total: size}
	defer func() {
		_, _ = fmt.Fprintln(progress.output)
	}()

	progress.show(0)

	_, copyErr := io.CopyN(&progress, source, size)
	if err := errors.Join(copyErr, target.Close()); err != nil {
		return err
	}

	progress.show(100)

	return nil
}

type progressWriter struct {
	target  io.Writer
	output  io.Writer
	total   int64
	written int64
	percent int
}

func (p *progressWriter) Write(data []byte) (int, error) {
	n, err := p.target.Write(data)
	p.written += int64(n)

	if p.written < p.total {
		percent := min(99, int(float64(p.written)*100/float64(p.total)))
		if percent != p.percent {
			p.show(percent)
		}
	}

	return n, err
}

func (p *progressWriter) show(percent int) {
	const width = 20
	filled := percent * width / 100
	_, _ = fmt.Fprintf(p.output, "\r[%s%s] %3d%%",
		strings.Repeat("#", filled), strings.Repeat("-", width-filled), percent)
	p.percent = percent
}
