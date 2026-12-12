package minio

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"

	domain "github.com/krackl1n/careeria/services/file/internal/domain"
	"github.com/krackl1n/careeria/services/file/internal/domain/content"
	"github.com/krackl1n/careeria/services/file/internal/domain/storage"
)

func (c *Client) Inspect(ctx context.Context, o storage.Object) (content.Metadata, error) {
	reader, err := c.Open(ctx, o)
	if err != nil {
		return content.Metadata{}, err
	}
	defer reader.Close()
	temp, err := os.CreateTemp(c.cfg.TempDir, "file-inspection-*")
	if err != nil {
		return content.Metadata{}, fmt.Errorf("create inspection spool: %w", err)
	}
	defer os.Remove(temp.Name())
	defer temp.Close()
	hash := sha256.New()
	size, err := io.Copy(io.MultiWriter(temp, hash), io.LimitReader(reader, c.cfg.MaxInspectBytes+1))
	if err != nil {
		return content.Metadata{}, storageError("stream pinned content", err)
	}
	if size > c.cfg.MaxInspectBytes {
		return content.Metadata{}, fmt.Errorf("inspection byte limit: %w", domain.ErrContentRejected)
	}
	header := make([]byte, 512)
	n, err := temp.ReadAt(header, 0)
	if err != nil && err != io.EOF {
		return content.Metadata{}, fmt.Errorf("inspect content signature: %w", err)
	}
	mimeType, _, err := mime.ParseMediaType(http.DetectContentType(header[:n]))
	if err != nil {
		return content.Metadata{}, fmt.Errorf("detect content type: %w", err)
	}
	if mimeType == "application/zip" {
		if docx(temp, size) {
			mimeType = "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
		}
	}
	return content.Metadata{MIMEType: mimeType, SizeBytes: size, SHA256: hex.EncodeToString(hash.Sum(nil))}, nil
}

func docx(reader io.ReaderAt, size int64) bool {
	z, err := zip.NewReader(reader, size)
	if err != nil {
		return false
	}
	hasDocument := false
	var types *zip.File
	for _, f := range z.File {
		if f.Name == "word/document.xml" {
			hasDocument = true
		}
		if f.Name == "[Content_Types].xml" {
			types = f
		}
	}
	if !hasDocument || types == nil || types.UncompressedSize64 > 65536 {
		return false
	}
	r, err := types.Open()
	if err != nil {
		return false
	}
	defer r.Close()
	var parsed struct {
		Overrides []struct {
			PartName    string `xml:"PartName,attr"`
			ContentType string `xml:"ContentType,attr"`
		} `xml:"Override"`
	}
	if err := xml.NewDecoder(io.LimitReader(r, 65537)).Decode(&parsed); err != nil {
		return false
	}
	for _, entry := range parsed.Overrides {
		if entry.PartName == "/word/document.xml" && entry.ContentType == "application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml" {
			return true
		}
	}
	return false
}
