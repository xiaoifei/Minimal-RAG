package app

import (
	"context"
	"log"
	"os"
	"sync"

	"xiaoifei.top/go-rag/chat"
	"xiaoifei.top/go-rag/config"
	"xiaoifei.top/go-rag/ingest"
	"xiaoifei.top/go-rag/llm"
	"xiaoifei.top/go-rag/rag"
	"xiaoifei.top/go-rag/vector"
	"xiaoifei.top/go-rag/vector/pgvector"
)

func Run(ctx context.Context, cfg config.Config) error {
	logger := log.New(os.Stderr, "[rag] ", log.LstdFlags)

	ctx2, cancel := context.WithCancel(ctx)
	defer cancel()

	client := llm.NewLLM(cfg)
	embeddr := llm.NewEmbedding(cfg)

	store, err := openStore(ctx, cfg)
	if err != nil {
		logger.Printf("vector store disabled: %v\n", err)
	}
	if store != nil {
		logger.Println("vector store ready")
		defer store.Close()
	}

	var wg sync.WaitGroup
	if store != nil {
		wg.Go(func() {
			opts := ingest.Options{
				SourceDir:    cfg.IngestDir,
				ProcessedDir: cfg.ProcessedDir,
			}
			if err := ingest.Watch(ctx2, opts, embeddr, store, logger); err != nil && ctx.Err() == nil {
				logger.Printf("watcher stopped: %v", err)
			}
		})
		logger.Printf("watching %s for new documents", cfg.IngestDir)
	}

	// get a retriever
	var retriever *rag.Retriever
	if store != nil {
		retriever = rag.New(embeddr, store, rag.Options{
			TopK:     5,
			Rewriter: rag.NewRewriter(client),
		})
	}

	replErr := chat.RunREPL(ctx, client, retriever, chat.Options{
		SystemPromptFile: cfg.SystemPromptFile,
	})

	cancel()
	wg.Wait()
	return replErr
}

func openStore(ctx context.Context, cfg config.Config) (vector.Store, error) {
	if cfg.DatabaseURL == "" {
		return nil, nil
	}

	store, err := pgvector.New(ctx, pgvector.Options{
		DSN:          cfg.DatabaseURL,
		EmbeddingDim: cfg.EmbeddingDim,
	})
	// Return nil explicitly on error to avoid converting a typed nil pointer into a non-nil interface.
	if err != nil {
		return nil, err
	}
	return store, nil
}
