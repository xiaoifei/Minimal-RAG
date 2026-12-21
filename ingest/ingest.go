package ingest

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"xiaoifei.top/go-rag/llm"
	"xiaoifei.top/go-rag/vector"
)

const (
	defaultChunkSize = 1000
	defaultOverlap   = 100
)

type Options struct {
	SourceDir    string
	ProcessedDir string
	ChunkSize    int
	ChunkOverlap int
}

func processFile(ctx context.Context, path string, opts Options, embedder llm.Embedder, store vector.Store) error {
	if !supportedFormat(path) {
		return fmt.Errorf("unsupported format: %s", filepath.Ext(path))
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	_, err = processFileContent(ctx, path, data, opts, embedder, store)
	return err
}

// processFileContent processes the content of a supported file by splitting it
// into chunks, generating embeddings for each chunk, and storing the resulting
// documents in the vector store.
//
// It replaces any existing documents associated with the same source.
//
// The embedder and store must not be nil. The file format must be supported,
// and the content must not be empty. If ChunkSize or ChunkOverlap is not
// configured with valid values, default values are used.
//
// The function returns the number of successfully stored chunks, or an error
// if any processing or storage operation fails.
func processFileContent(ctx context.Context, source string, content []byte, opts Options, embedder llm.Embedder, store vector.Store) (int, error) {
	if embedder == nil {
		return 0, errors.New("embedder is required")
	}

	if store == nil {
		return 0, errors.New("vector store is required")
	}

	base := filepath.Base(source)
	if !supportedFormat(base) {
		return 0, fmt.Errorf("unsupported format: %s", filepath.Ext(base))
	}

	size := opts.ChunkSize
	if size <= 0 {
		size = defaultChunkSize
	}
	overlap := opts.ChunkOverlap
	if overlap < size {
		overlap = defaultOverlap
	}

	text := strings.TrimSpace(string(content))
	if text == "" {
		return 0, errors.New("file is empty")
	}
	if !utf8.ValidString(text) {
		return 0, fmt.Errorf("%s: must utf-8 encoding", base)
	}

	chunks := chunk(text, size, overlap)
	if len(chunks) == 0 {
		return 0, errors.New("No chunks produced")
	}

	vectors, err := embedder.Embed(ctx, chunks)
	if err != nil {
		return 0, fmt.Errorf("embed: %w", err)
	}
	if len(vectors) != len(chunks) {
		return 0, fmt.Errorf("embed: got %d vectors for  %d chunks;", len(vectors), len(chunks))
	}

	if err := store.DeleteBySource(ctx, base); err != nil {
		return 0, fmt.Errorf("delete existing documents: %w", err)
	}

	ingestedAt := time.Now().UTC().Format(time.RFC3339)
	docs := make([]vector.Document, len(vectors))
	for i := range vectors {
		docs[i] = vector.Document{
			ID:        fmt.Sprintf("%s#%d", base, i),
			Content:   chunks[i],
			Embedding: vectors[i],
			Metadata: map[string]string{
				"source":      base,
				"chunk_index": strconv.Itoa(i),
				"chunks":      strconv.Itoa(len(chunks)),
				"ingestedAt":  ingestedAt,
			},
		}
	}

	if err := store.Upsert(ctx, docs); err != nil {
		return 0, err
	}
	return len(vectors), nil
}

func supportedFormat(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".txt", ".md", ".markdown":
		return true
	}
	return false
}
