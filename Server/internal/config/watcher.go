package config

import (
	"log"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
)

type ReloadCallback func(oldCfg, newCfg *Config)

type Watcher struct {
	path        string
	currentCfg  *Config
	callbacks   []ReloadCallback
	mu          sync.Mutex
}

func NewWatcher(path string, initialCfg *Config) *Watcher {
	return &Watcher{path: path, currentCfg: initialCfg}
}

func (w *Watcher) OnReload(cb ReloadCallback) {
	w.mu.Lock()
	w.callbacks = append(w.callbacks, cb)
	w.mu.Unlock()
}

func (w *Watcher) Start() error {
	fsWatcher, err := fsnotify.NewWatcher()
	if err != nil {
		return err
	}

	if err := fsWatcher.Add(w.path); err != nil {
		return err
	}

	log.Printf("[config] watching %s for changes", w.path)

	var debounce *time.Timer

	go func() {
		for {
			select {
			case event, ok := <-fsWatcher.Events:
				if !ok {
					return
				}
				if event.Op&(fsnotify.Write|fsnotify.Create|fsnotify.Rename) == 0 {
					continue
				}
				if debounce != nil {
					debounce.Stop()
				}
				debounce = time.AfterFunc(300*time.Millisecond, func() {
					log.Printf("[config] file changed, reloading...")
					newCfg, err := Load(w.path)
					if err != nil {
						log.Printf("[config] reload failed: %v", err)
						return
					}
					w.mu.Lock()
					oldCfg := w.currentCfg
					w.currentCfg = newCfg
					for _, cb := range w.callbacks {
						cb(oldCfg, newCfg)
					}
					w.mu.Unlock()
					log.Printf("[config] reloaded successfully")
				})
			case err, ok := <-fsWatcher.Errors:
				if !ok {
					return
				}
				log.Printf("[config] watcher error: %v", err)
			}
		}
	}()

	return nil
}
