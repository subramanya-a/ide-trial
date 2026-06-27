package app

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"safecore-desktop/internal/api"

	"github.com/fsnotify/fsnotify"
)

type WorkspaceWatcher struct {
	root    string
	watcher *fsnotify.Watcher
	emit    func(api.WorkspaceFileChange)
	dirs    map[string]struct{}
	mu      sync.Mutex
}

func NewWorkspaceWatcher(root string, emit func(api.WorkspaceFileChange)) (*WorkspaceWatcher, error) {
	fsWatcher, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, fmt.Errorf("create workspace watcher: %w", err)
	}

	watcher := &WorkspaceWatcher{
		root:    filepath.Clean(root),
		watcher: fsWatcher,
		emit:    emit,
		dirs:    map[string]struct{}{},
	}
	if err := watcher.addRecursive(watcher.root); err != nil {
		_ = fsWatcher.Close()
		return nil, err
	}

	go watcher.loop()
	return watcher, nil
}

func (w *WorkspaceWatcher) Close() error {
	return w.watcher.Close()
}

func (w *WorkspaceWatcher) loop() {
	for {
		select {
		case event, ok := <-w.watcher.Events:
			if !ok {
				return
			}
			w.handleEvent(event)
		case _, ok := <-w.watcher.Errors:
			if !ok {
				return
			}
		}
	}
}

func (w *WorkspaceWatcher) handleEvent(event fsnotify.Event) {
	absPath := filepath.Clean(event.Name)
	if absPath == "" || absPath == "." {
		return
	}
	if w.shouldIgnorePath(absPath) {
		return
	}

	kind := watchEventKind(event.Op)
	if kind == "" {
		return
	}

	info, err := os.Stat(absPath)
	exists := err == nil
	isDir := exists && info.IsDir()

	if !exists {
		w.mu.Lock()
		_, isDir = w.dirs[absPath]
		if kind == "remove" || kind == "rename" {
			delete(w.dirs, absPath)
		}
		w.mu.Unlock()
	}

	if exists && isDir && kind == "create" {
		_ = w.addRecursive(absPath)
	}

	relativePath, err := filepath.Rel(w.root, absPath)
	if err != nil {
		return
	}
	relativePath = filepath.ToSlash(relativePath)
	if relativePath == "." {
		return
	}
	if !isDir && !strings.HasSuffix(strings.ToLower(relativePath), ".md") {
		return
	}

	w.emit(api.WorkspaceFileChange{
		WorkspacePath: w.root,
		RelativePath:  relativePath,
		Kind:          kind,
		IsDirectory:   isDir,
		Exists:        exists,
	})
}

func (w *WorkspaceWatcher) addRecursive(root string) error {
	return filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if !d.IsDir() {
			return nil
		}
		if w.shouldIgnorePath(path) {
			if path != root {
				return filepath.SkipDir
			}
			return nil
		}

		if err := w.watcher.Add(path); err != nil {
			return nil
		}
		w.mu.Lock()
		w.dirs[path] = struct{}{}
		w.mu.Unlock()
		return nil
	})
}

func (w *WorkspaceWatcher) shouldIgnorePath(path string) bool {
	if path == "" {
		return true
	}
	rel, err := filepath.Rel(w.root, path)
	if err != nil {
		return true
	}
	rel = filepath.ToSlash(rel)
	if rel == "." {
		return false
	}
	for _, part := range strings.Split(rel, "/") {
		if part == workspaceDirName || part == ".git" {
			return true
		}
	}
	return false
}

func watchEventKind(op fsnotify.Op) string {
	switch {
	case op&fsnotify.Create == fsnotify.Create:
		return "create"
	case op&fsnotify.Write == fsnotify.Write:
		return "write"
	case op&fsnotify.Remove == fsnotify.Remove:
		return "remove"
	case op&fsnotify.Rename == fsnotify.Rename:
		return "rename"
	default:
		return ""
	}
}
