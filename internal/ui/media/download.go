package media

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

const maxImageBytes = 25 << 20

// cachedDownload returns the file in the image cache holding src,
// downloading it the first time.
func cachedDownload(dataDir, src string) (string, error) {
	sum := sha256.Sum256([]byte(src))
	cache := filepath.Join(dataDir, "cache", "images")
	if err := os.MkdirAll(cache, 0o700); err != nil {
		return "", err
	}
	file := filepath.Join(cache, hex.EncodeToString(sum[:12])+path.Ext(strings.SplitN(src, "?", 2)[0]))
	if _, err := os.Stat(file); err == nil {
		return file, nil
	}
	if err := download(src, file); err != nil {
		return "", err
	}
	return file, nil
}

func download(src, file string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, src, nil)
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download failed: %s", resp.Status)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, maxImageBytes+1))
	if err != nil {
		return err
	}
	if len(b) > maxImageBytes {
		return errors.New("the image is larger than 25 MB")
	}
	// A temporary file of its own: the same image can be loading for
	// two messages at once.
	tmp, err := os.CreateTemp(filepath.Dir(file), filepath.Base(file)+".*.part")
	if err != nil {
		return err
	}
	_, err = tmp.Write(b)
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(tmp.Name(), file)
	}
	if err != nil {
		_ = os.Remove(tmp.Name())
	}
	return err
}
