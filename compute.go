package main

import (
	"encoding/hex"
	"io"
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"time"
)

const copyBufSize = 2 * 1024 * 1024

var bufPool = sync.Pool{
	New: func() interface{} {
		return make([]byte, copyBufSize)
	},
}

func computeSingleFile(path string, algo *algoDef) fileResult {
	f, err := os.Open(path)
	if err != nil {
		return fileResult{path, "", err}
	}
	defer f.Close()

	h := algo.Factory()
	buf := bufPool.Get().([]byte)
	defer bufPool.Put(buf)

	if _, err := io.CopyBuffer(h, f, buf); err != nil {
		return fileResult{path, "", err}
	}
	return fileResult{path, hex.EncodeToString(h.Sum(nil)), nil}
}

func computeBatch(files []string, algo *algoDef, onProgress func(done, total int)) []fileResult {
	sem := make(chan struct{}, runtime.NumCPU())
	var wg sync.WaitGroup
	results := make([]fileResult, len(files))

	var totalBytes int64
	sizes := make([]int64, len(files))
	for i, f := range files {
		info, err := os.Stat(f)
		if err == nil {
			sizes[i] = info.Size()
			totalBytes += info.Size()
		}
	}

	var processedBytes int64
	var completedFiles int64
	total := len(files)
	done := make(chan struct{})

	for i, f := range files {
		wg.Add(1)
		go func(idx int, path string, size int64) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			results[idx] = computeSingleFile(path, algo)

			atomic.AddInt64(&processedBytes, size)
			atomic.AddInt64(&completedFiles, 1)
		}(i, f, sizes[i])
	}

	if onProgress != nil {
		ticker := time.NewTicker(500 * time.Millisecond)
		go func() {
			defer ticker.Stop()
			for {
				select {
				case <-done:
					onProgress(total, total)
					return
				case <-ticker.C:
					bytesDone := atomic.LoadInt64(&processedBytes)
					if totalBytes > 0 {
						percent := float64(bytesDone) / float64(totalBytes)
						doneFiles := int(percent * float64(total))
						if doneFiles > total {
							doneFiles = total
						}
						onProgress(doneFiles, total)
					} else {
						doneFiles := int(atomic.LoadInt64(&completedFiles))
						onProgress(doneFiles, total)
					}
				}
			}
		}()
	}

	wg.Wait()
	close(done)
	return results
}