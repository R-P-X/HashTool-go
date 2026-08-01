package main

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"strings"
)

func exportCalculateMode(results []fileResult, algoName, filePath string) error {
	f, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer f.Close()

	// 写入 UTF-8 BOM 解决 Excel 乱码
	f.Write([]byte{0xEF, 0xBB, 0xBF})

	writer := csv.NewWriter(f)
	defer writer.Flush()

	if err := writer.Write([]string{"文件名", "算法", "哈希值"}); err != nil {
		return err
	}
	for _, r := range results {
		if r.err == nil {
			if err := writer.Write([]string{filepath.Base(r.path), algoName, r.hash}); err != nil {
				return err
			}
		}
	}
	return nil
}

// exportVerifyMode 导出校验结果，使用预先解析的 hashSet 保证与显示一致
func exportVerifyMode(results []fileResult, algoName, filePath string, hashSet map[string]bool) error {
	f, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer f.Close()

	f.Write([]byte{0xEF, 0xBB, 0xBF})

	writer := csv.NewWriter(f)
	defer writer.Flush()

	if err := writer.Write([]string{"状态", "文件名", "算法", "哈希值"}); err != nil {
		return err
	}

	for _, r := range results {
		var status string
		if r.err != nil {
			status = "❌ 读取失败"
		} else if hashSet[strings.ToLower(r.hash)] {
			status = "✅ 匹配成功"
		} else {
			status = "❌ 匹配失败"
		}
		if err := writer.Write([]string{status, filepath.Base(r.path), algoName, r.hash}); err != nil {
			return err
		}
	}
	return nil
}