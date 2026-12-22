package common

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strings"
	"unicode"
	"unicode/utf8"

	interfaces "github.com/ErickLabrada/PodLoom/apps/api/internal/common/application/interfaces"
	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/common/domain/dto"
)

const (
	MaxDocumentBytes = 20 << 20

	maxTitleLength = 200
	maxUrlLength   = 2000
)

var (
	ErrFileTooLarge    = errors.New("file is larger than 20 MB")
	ErrUnsupportedFile = errors.New("file must be a PDF, PNG, JPEG, WebP, DOCX or Markdown document")
)

// What a file is served as, and what its first bytes must look like.
var documentTypes = map[string]struct{ contentType, detected string }{
	".pdf":      {"application/pdf", "application/pdf"},
	".png":      {"image/png", "image/png"},
	".jpg":      {"image/jpeg", "image/jpeg"},
	".jpeg":     {"image/jpeg", "image/jpeg"},
	".webp":     {"image/webp", "image/webp"},
	".docx":     {"application/vnd.openxmlformats-officedocument.wordprocessingml.document", "application/zip"},
	".md":       {"text/markdown; charset=utf-8", "text/"},
	".markdown": {"text/markdown; charset=utf-8", "text/"},
}

// ParseLink checks and trims a link.
func ParseLink(link string) (*url.URL, string, error) {
	link = strings.TrimSpace(link)
	parsed, err := url.Parse(link)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return nil, "", errors.New("enter a full link starting with http:// or https://")
	}
	if len(link) > maxUrlLength {
		return nil, "", fmt.Errorf("the link must be at most %d characters", maxUrlLength)
	}
	return parsed, link, nil
}

// ParseDocumentLink checks a link and, without a title, names it after its site.
func ParseDocumentLink(title, link string) (string, string, error) {
	parsed, link, err := ParseLink(link)
	if err != nil {
		return "", "", err
	}
	title = strings.TrimSpace(title)
	if title == "" {
		title = parsed.Host
	}
	if utf8.RuneCountInString(title) > maxTitleLength {
		return "", "", fmt.Errorf("the name must be at most %d characters", maxTitleLength)
	}
	return title, link, nil
}

// StoreDocument checks an uploaded document and stores it in the folder under
// a random name.
func StoreDocument(ctx context.Context, storage interfaces.StorageRepository, folder, fileName string, file io.Reader, size int64) (*dtos.StoredDocumentDto, error) {
	if size > MaxDocumentBytes {
		return nil, ErrFileTooLarge
	}
	name := cleanFileName(fileName)
	ext := strings.ToLower(path.Ext(name))
	kind, ok := documentTypes[ext]
	if !ok || size == 0 {
		return nil, ErrUnsupportedFile
	}
	body := bufio.NewReaderSize(file, 512)
	head, err := body.Peek(512)
	if err != nil && err != io.EOF {
		return nil, err
	}
	if !strings.HasPrefix(http.DetectContentType(head), kind.detected) {
		return nil, ErrUnsupportedFile
	}

	random := make([]byte, 16)
	if _, err := rand.Read(random); err != nil {
		return nil, err
	}
	key := folder + "/" + hex.EncodeToString(random) + ext
	if err := storage.Put(ctx, key, body, size, kind.contentType); err != nil {
		return nil, fmt.Errorf("storing document: %w", err)
	}
	return &dtos.StoredDocumentDto{StorageKey: key, FileName: name, ContentType: kind.contentType, Size: size}, nil
}

// DiscardDocument removes a stored file that couldn't be saved.
func DiscardDocument(ctx context.Context, storage interfaces.StorageRepository, key string) {
	if err := storage.Delete(ctx, key); err != nil {
		fmt.Println("removing unsaved document:", err)
	}
}

// Drops any folder and control characters, and keeps the extension when the
// name is too long.
func cleanFileName(name string) string {
	name = path.Base(strings.ReplaceAll(name, "\\", "/"))
	name = strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, name))
	if runes := []rune(name); len(runes) > maxTitleLength {
		ext := []rune(path.Ext(name))
		if len(ext) < 12 {
			name = string(runes[:maxTitleLength-len(ext)]) + string(ext)
		}
	}
	return name
}
