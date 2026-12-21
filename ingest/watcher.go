package ingest

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
	"xiaoifei.top/go-rag/llm"
	"xiaoifei.top/go-rag/vector"
)

const debounceDelay = 500 * time.Millisecond

func Watch(ctx context.Context, opts Options, embedder llm.Embedder, store vector.Store, logger *log.Logger) error {
	if opts.ProcessedDir == "" || opts.SourceDir == "" {
		return errors.New("directories not exists")
	}

	if isSame, err := isSamePath(opts.SourceDir, opts.ProcessedDir); err != nil {
		return fmt.Errorf("compare directories: %w", err)
	} else if isSame {
		return errors.New("source and processed directories must differ")
	}
	err := os.MkdirAll(opts.SourceDir, 0o755)
	if err != nil {
		return err
	}
	err = os.MkdirAll(opts.ProcessedDir, 0o755)
	if err != nil {
		return err
	}

	w, err := fsnotify.NewWatcher()
	if err != nil {
		return fmt.Errorf("create watcher: %w", err)
	}
	defer w.Close()
	if err := w.Add(opts.SourceDir); err != nil {
		return fmt.Errorf("watch source dir: %w", err)
	}

	processedDir, err := filepath.Abs(opts.ProcessedDir)
	if err != nil {
		return fmt.Errorf("resolve processed dir: %w", err)
	}

	handle := func(path string) {
		if err := processFile(ctx, path, opts, embedder, store); err != nil { // sync proces file
			logger.Printf("process file \"%s\" err: %v", filepath.Base(path), err)
			return
		}
		dst := filepath.Join(processedDir, filepath.Base(path))
		if err := os.Rename(path, dst); err != nil {
			logger.Printf("move %s to processed: %v", filepath.Base(path), err)
			return
		}
		logger.Printf("ingested %s", filepath.Base(path))
	}

	// Scan the existing files in the directory, fsnotify.Watcher is responsible for handling newly added files
	entries, err := os.ReadDir(opts.SourceDir)
	if err != nil {
		return fmt.Errorf("read source dir: %w", err)
	}
	for _, e := range entries {
		if e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		// TODO: need to use workpool
		go handle(filepath.Join(opts.SourceDir, e.Name()))
	}

	var (
		timersMu sync.Mutex
		timers   = make(map[string]*time.Timer)
	)

	schedule := func(path string) {
		timersMu.Lock()
		defer timersMu.Unlock()
		if t, ok := timers[path]; ok {
			t.Reset(debounceDelay)
			return
		}

		timers[path] = time.AfterFunc(debounceDelay, func() {
			timersMu.Lock()
			delete(timers, path)
			timersMu.Unlock()
			handle(path)
		})
	}

	for {
		select {
		case <-ctx.Done():
			return nil
		case ev, ok := <-w.Events:
			if !ok {
				return nil
			}
			if ev.Op&(fsnotify.Create|fsnotify.Write) == 0 {
				continue
			}
			if !shouldProcess(ev.Name, processedDir) {
				continue
			}
			schedule(ev.Name)
		case err, ok := <-w.Errors:
			if !ok {
				return nil
			}
			logger.Printf("watcher error: %v", err)
		}
	}
}

func shouldProcess(path string, dir string) bool {
	if strings.HasPrefix(filepath.Base(path), ".") {
		return false
	}
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		return false
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return false
	}
	if dir != "" && strings.HasPrefix(abs, dir+string(filepath.Separator)) {
		return false
	}

	return true
}

func isSamePath(path1, path2 string) (bool, error) {
	a, err := filepath.Abs(path1)
	if err != nil {
		return false, err
	}

	b, err := filepath.Abs(path2)
	if err != nil {
		return false, err
	}

	a = filepath.Clean(a)
	b = filepath.Clean(b)

	if runtime.GOOS == "windows" {
		return strings.EqualFold(a, b), nil
	}

	return a == b, nil
}
