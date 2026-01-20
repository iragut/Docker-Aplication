package services

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
)

var upload_dir string
var max_upload_size int64
var allowed_extensions []string

func Init_upload_service(dir string, max_size int64, extensions []string) error {
	upload_dir = dir
	max_upload_size = max_size
	allowed_extensions = extensions

	dirs := []string{
		filepath.Join(upload_dir, "waypoints"),
		filepath.Join(upload_dir, "reviews"),
	}

	for _, d := range dirs {
		if err := os.MkdirAll(d, 0755); err != nil {
			return fmt.Errorf("failed to create upload directory: %w", err)
		}
	}

	return nil
}

func Save_image(file multipart.File, header *multipart.FileHeader, category string) (string, error) {
	if header.Size > max_upload_size {
		return "", fmt.Errorf("file size exceeds maximum allowed size of %d bytes", max_upload_size)
	}

	ext := strings.ToLower(filepath.Ext(header.Filename))
	ext = strings.TrimPrefix(ext, ".")

	valid := false
	for _, allowed := range allowed_extensions {
		if ext == allowed {
			valid = true
			break
		}
	}

	if !valid {
		return "", fmt.Errorf("file extension .%s not allowed. Allowed: %v", ext, allowed_extensions)
	}

	filename, err := generate_filename(ext)
	if err != nil {
		return "", err
	}

	full_path := filepath.Join(upload_dir, category, filename)

	dst, err := os.Create(full_path)
	if err != nil {
		return "", fmt.Errorf("failed to create destination file: %w", err)
	}
	defer dst.Close()

	if _, err := io.Copy(dst, file); err != nil {
		return "", fmt.Errorf("failed to save file: %w", err)
	}

	return fmt.Sprintf("/uploads/%s/%s", category, filename), nil
}

func generate_filename(ext string) (string, error) {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes) + "." + ext, nil
}

func Delete_image(image_path string) error {
	if image_path == "" {
		return nil
	}

	rel_path := strings.TrimPrefix(image_path, "/")
	full_path := filepath.Join(".", rel_path)

	if err := os.Remove(full_path); err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	return nil
}
