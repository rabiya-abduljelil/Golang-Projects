package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

const (
	maxUploadBytes = 2 << 20 // 2 MB
	uploadDir      = "uploads"
)

func (app *application) handleUploadProductImage(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	existing, err := app.products.ByID(r.Context(), id)
	if err != nil {
		writeDomainError(w, err)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxUploadBytes+4096)
	if err := r.ParseMultipartForm(maxUploadBytes); err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, envelope{"error": "multipart form invalid or exceeds 2MB limit"}, nil)
		return
	}

	file, _, err := r.FormFile("image")
	if err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, envelope{"error": "missing 'image' file field"}, nil)
		return
	}
	defer file.Close()

	headerBuf := make([]byte, 512)
	n, err := io.ReadFull(file, headerBuf)
	if err != nil && err != io.ErrUnexpectedEOF {
		writeJSON(w, http.StatusUnprocessableEntity, envelope{"error": "unable to read uploaded file"}, nil)
		return
	}
	detectedType := http.DetectContentType(headerBuf[:n])

	var ext string
	switch detectedType {
	case "image/jpeg":
		ext = ".jpg"
	case "image/png":
		ext = ".png"
	case "image/webp":
		ext = ".webp"
	default:
		writeJSON(w, http.StatusUnprocessableEntity, envelope{
			"error": "unsupported image type; allowed: image/jpeg, image/png, image/webp",
		}, nil)
		return
	}

	if err := os.MkdirAll(uploadDir, 0o755); err != nil {
		writeDomainError(w, err)
		return
	}

	newKey := fmt.Sprintf("%s-%d%s", id, time.Now().UTC().UnixNano(), ext)
	dstPath := filepath.Join(uploadDir, newKey)

	dst, err := os.Create(dstPath)
	if err != nil {
		writeDomainError(w, err)
		return
	}

	if _, err := dst.Write(headerBuf[:n]); err != nil {
		dst.Close()
		_ = os.Remove(dstPath)
		writeDomainError(w, err)
		return
	}

	written, err := io.Copy(dst, io.LimitReader(file, maxUploadBytes-int64(n)+1))
	dst.Close()
	if err != nil {
		_ = os.Remove(dstPath)
		writeDomainError(w, err)
		return
	}
	if int64(n)+written > maxUploadBytes {
		_ = os.Remove(dstPath)
		writeJSON(w, http.StatusUnprocessableEntity, envelope{"error": "image exceeds 2MB maximum size"}, nil)
		return
	}

	if existing.ImageKey != "" {
		_ = os.Remove(filepath.Join(uploadDir, existing.ImageKey))
	}

	if err := app.products.SetImage(r.Context(), id, newKey, detectedType); err != nil {
		_ = os.Remove(dstPath)
		writeDomainError(w, err)
		return
	}

	updated, _ := app.products.ByID(r.Context(), id)
	writeJSON(w, http.StatusOK, envelope{"data": updated}, nil)
}

func (app *application) handleGetProductImage(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	prod, err := app.products.ByID(r.Context(), id)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	if prod.ImageKey == "" {
		writeJSON(w, http.StatusNotFound, envelope{"error": "product has no image"}, nil)
		return
	}

	fullPath := filepath.Join(uploadDir, filepath.Base(prod.ImageKey))
	if _, err := os.Stat(fullPath); err != nil {
		writeJSON(w, http.StatusNotFound, envelope{"error": "image file not found"}, nil)
		return
	}

	w.Header().Set("Content-Type", prod.ImageType)
	http.ServeFile(w, r, fullPath)
}
