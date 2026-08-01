package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// parseHashes 根据当前选中的算法，动态生成精确长度的正则表达式，在全文提取匹配。
// 匹配不到时返回空 map，由上层逻辑弹窗提示用户。
func parseHashes(text string, algo *algoDef) map[string]bool {
	result := make(map[string]bool)
	if algo == nil {
		return result
	}
	// 获取当前算法的输出长度：Size() 返回字节数，十六进制文本长度为 Size * 2
	hexLen := algo.Factory().Size() * 2
	pattern := fmt.Sprintf("[0-9a-fA-F]{%d}", hexLen)
	regex := regexp.MustCompile(pattern)

	matches := regex.FindAllString(text, -1)
	for _, m := range matches {
		result[strings.ToLower(m)] = true
	}
	return result
}

func getAlgoIdx(algoNames []string, name string) int {
	for i, n := range algoNames {
		if n == name {
			return i
		}
	}
	return 0
}

func expandPaths(paths []string) []string {
	var files []string
	for _, p := range paths {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		abs, err := filepath.Abs(p)
		if err != nil {
			fmt.Fprintf(os.Stderr, "warning: invalid path %s: %v\n", p, err)
			continue
		}
		info, err := os.Stat(abs)
		if err != nil {
			fmt.Fprintf(os.Stderr, "warning: cannot access %s: %v\n", abs, err)
			continue
		}
		if info.IsDir() {
			filepath.WalkDir(abs, func(path string, d fs.DirEntry, err error) error {
				if err != nil {
					return nil
				}
				if !d.IsDir() {
					files = append(files, path)
				}
				return nil
			})
		} else {
			files = append(files, abs)
		}
	}
	return files
}