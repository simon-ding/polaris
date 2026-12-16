//go:build go1.27 && !http2legacy

package buildin

import (
	"fmt"
	"io/fs"

	"polaris/pkg"
)

var errUnavailable = fmt.Errorf("built-in torrent downloader is not available with this Go toolchain; use an external download client")

func NewDownloader(downloadDir string) (*Downloader, error) {
	return &Downloader{dir: downloadDir}, nil
}

type Downloader struct {
	dir string
}

func (d *Downloader) GetAll() ([]pkg.Torrent, error) {
	return nil, nil
}

func (d *Downloader) Download(link, hash, dir string) (pkg.Torrent, error) {
	return nil, errUnavailable
}

type Torrent struct {
	hash string
	dir  string
}

func (t *Torrent) Name() (string, error) {
	return "", errUnavailable
}

func (t *Torrent) TotalSize() int64 {
	return 0
}

func (t *Torrent) Progress() (int, error) {
	return 0, errUnavailable
}

func (t *Torrent) Stop() error {
	return nil
}

func (t *Torrent) Start() error {
	return errUnavailable
}

func (t *Torrent) Remove() error {
	return errUnavailable
}

func (t *Torrent) Exists() bool {
	return false
}

func (t *Torrent) SeedRatio() (float64, error) {
	return 0, nil
}

func (t *Torrent) GetHash() string {
	return t.hash
}

func (t *Torrent) WalkFunc() func(fn func(path string, info fs.FileInfo) error) error {
	return func(fn func(path string, info fs.FileInfo) error) error {
		return errUnavailable
	}
}
