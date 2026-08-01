package main

import (
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/widget"
)

// 全局变量：保存校验模式下的哈希集合，用于导出时保持一致
var currentHashSet map[string]bool

func runGUI() {
	myApp := app.NewWithID("com.example.hashtool")
	w := myApp.NewWindow("HashTool - 文件哈希计算器")
	w.Resize(fyne.NewSize(960, 600))
	w.SetIcon(appIcon)

	var files []string
	var results []fileResult
	var computing bool

	algoNames := make([]string, len(algorithms))
	for i, a := range algorithms {
		algoNames[i] = a.Name
	}
	algoSelect := widget.NewSelect(algoNames, nil)
	algoSelect.SetSelectedIndex(0)

	modeCalc := true

	fileList := widget.NewList(
		func() int { return len(files) },
		func() fyne.CanvasObject {
			label := widget.NewLabel("")
			label.Alignment = fyne.TextAlignLeading
			return label
		},
		func(id widget.ListItemID, item fyne.CanvasObject) {
			if id < len(files) {
				item.(*widget.Label).SetText(filepath.Base(files[id]))
			}
		},
	)
	fileList.HideSeparators = true
	fileListScroll := container.NewScroll(fileList)

	emptyHint := widget.NewLabelWithStyle("暂无文件，拖放或添加文件", fyne.TextAlignCenter, fyne.TextStyle{Italic: true})
	emptyHintContainer := container.NewStack(fileListScroll, emptyHint)
	updateEmptyHint := func() {
		if len(files) == 0 {
			emptyHint.Show()
		} else {
			emptyHint.Hide()
		}
	}
	updateEmptyHint()

	fileHeader := container.NewVBox(
		widget.NewLabelWithStyle("文件列表", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		container.NewCenter(widget.NewLabel("💡 拖放文件或文件夹到窗口即可添加")),
	)

	hashEntry := widget.NewMultiLineEntry()
	hashEntry.SetPlaceHolder("输入预期的哈希值（每行一个）或导入哈希文件")
	hashEntry.Wrapping = fyne.TextWrapWord

	importHashBtn := widget.NewButton("导入哈希", func() {
		if computing {
			return
		}
		dialog.NewFileOpen(func(reader fyne.URIReadCloser, err error) {
			if err != nil || reader == nil {
				return
			}
			defer reader.Close()
			data, err := io.ReadAll(reader)
			if err != nil {
				dialog.ShowError(fmt.Errorf("读取文件失败: %v", err), w)
				return
			}
			hashEntry.SetText(string(data))
		}, w).Show()
	})

	hashEntryContainer := container.NewStack(hashEntry)
	hashEntryContainer.Hide()

	resultLabel := widget.NewLabel("")
	resultLabel.Wrapping = fyne.TextWrapWord
	resultLabel.Selectable = true
	resultHeader := widget.NewLabelWithStyle("结果", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})

	progress := widget.NewProgressBar()
	progress.Value = 0
	progressStatus := widget.NewLabel("0 / 0")
	busy := widget.NewProgressBarInfinite()
	busy.Hide()

	addBtn := widget.NewButton("添加文件", nil)
	clearBtn := widget.NewButton("清空文件", nil)
	startBtn := widget.NewButton("开始计算", nil)
	saveBtn := widget.NewButton("保存结果", nil)

	modeRadio := widget.NewRadioGroup([]string{"计算模式", "校验模式"}, func(s string) {
		modeCalc = (s == "计算模式")
		if modeCalc {
			hashEntryContainer.Hide()
			startBtn.SetText("开始计算")
			importHashBtn.Disable()
		} else {
			hashEntryContainer.Show()
			startBtn.SetText("开始校验")
			importHashBtn.Enable()
		}
		results = nil
		currentHashSet = nil
		resultLabel.SetText("")
	})
	modeRadio.Horizontal = true
	modeRadio.SetSelected("计算模式")
	importHashBtn.Disable()

	updateAfterFileChange := func() {
		fileList.Refresh()
		updateEmptyHint()
		results = nil
		currentHashSet = nil
		resultLabel.SetText("")
		progress.SetValue(0)
		progressStatus.SetText(fmt.Sprintf("0 / %d", len(files)))
	}

	addBtn.OnTapped = func() {
		if computing {
			return
		}
		dialog.NewFileOpen(func(reader fyne.URIReadCloser, err error) {
			if err != nil || reader == nil {
				return
			}
			raw := reader.URI().Path()
			raw = filepath.FromSlash(raw)
			expanded := expandPaths([]string{raw})
			files = append(files, expanded...)
			reader.Close()
			updateAfterFileChange()
		}, w).Show()
	}

	clearBtn.OnTapped = func() {
		if computing {
			return
		}
		files = nil
		results = nil
		currentHashSet = nil
		resultLabel.SetText("")
		progress.SetValue(0)
		progressStatus.SetText("0 / 0")
		fileList.Refresh()
		updateEmptyHint()
	}

	w.SetOnDropped(func(_ fyne.Position, uris []fyne.URI) {
		if computing {
			return
		}
		for _, uri := range uris {
			raw := uri.Path()
			raw = filepath.FromSlash(raw)
			expanded := expandPaths([]string{raw})
			files = append(files, expanded...)
		}
		updateAfterFileChange()
	})

	startBtn.OnTapped = func() {
		if computing {
			return
		}
		if len(files) == 0 {
			dialog.ShowInformation("提示", "请先添加文件", w)
			return
		}

		algoIdx := getAlgoIdx(algoNames, algoSelect.Selected)
		algo := &algorithms[algoIdx]

		var hashSet map[string]bool
		if !modeCalc {
			if strings.TrimSpace(hashEntry.Text) == "" {
				dialog.ShowInformation("提示", "校验模式需要输入预期的哈希值", w)
				return
			}
			hashSet = parseHashes(hashEntry.Text, algo)
			if len(hashSet) == 0 {
				dialog.ShowInformation("提示", fmt.Sprintf("未检测到当前算法（%s）对应的有效哈希，请检查输入内容。", algo.Name), w)
				return
			}
			currentHashSet = hashSet
		} else {
			currentHashSet = nil
		}

		computing = true
		startBtn.Disable()
		addBtn.Disable()
		clearBtn.Disable()
		importHashBtn.Disable()
		saveBtn.Disable()
		busy.Show()
		progress.SetValue(0)
		progressStatus.SetText(fmt.Sprintf("0 / %d", len(files)))
		resultLabel.SetText("")
		results = nil
		hashEntry.Disable()

		go func() {
			computeResults := computeBatch(files, algo, func(done, total int) {
				fyne.Do(func() {
					progress.SetValue(float64(done) / float64(total))
					progressStatus.SetText(fmt.Sprintf("%d / %d", done, total))
				})
			})

			fyne.Do(func() {
				progress.SetValue(1.0)
				busy.Hide()
				progressStatus.SetText(fmt.Sprintf("%d / %d", len(files), len(files)))
				results = computeResults

				var sb strings.Builder
				if modeCalc {
					sb.WriteString(fmt.Sprintf("=== 计算结果 (%s) ===\n\n", algo.Name))
					for _, r := range results {
						if r.err == nil {
							sb.WriteString(filepath.Base(r.path) + "\n")
							sb.WriteString(fmt.Sprintf("%s: %s\n", algo.Name, r.hash))
							sb.WriteString("\n")
						} else {
							sb.WriteString(fmt.Sprintf("⚠️ %s\n读取失败 (%v)\n\n", filepath.Base(r.path), r.err))
						}
					}
				} else {
					sb.WriteString(fmt.Sprintf("=== 校验结果 (%s) ===\n\n", algo.Name))
					var successNames []string
					var failureNames []string
					var failureHashes []string

					for _, r := range results {
						name := filepath.Base(r.path)
						if r.err != nil {
							failureNames = append(failureNames, name)
							failureHashes = append(failureHashes, fmt.Sprintf("读取失败 (%v)", r.err))
						} else if currentHashSet[strings.ToLower(r.hash)] {
							successNames = append(successNames, name)
						} else {
							failureNames = append(failureNames, name)
							failureHashes = append(failureHashes, fmt.Sprintf("实际哈希: %s", r.hash))
						}
					}

					if len(successNames) > 0 {
						sb.WriteString("匹配成功:\n")
						for _, name := range successNames {
							sb.WriteString("  🟢 " + name + "\n")
						}
						sb.WriteString("\n")
					}
					if len(failureNames) > 0 {
						sb.WriteString("匹配失败:\n")
						for i, name := range failureNames {
							sb.WriteString("  🔴 " + name + "\n")
							sb.WriteString("    " + failureHashes[i] + "\n")
							sb.WriteString("\n")
						}
					}
					if len(successNames) == 0 && len(failureNames) == 0 {
						sb.WriteString("（无结果）\n")
					}
				}

				resultLabel.SetText(sb.String())

				computing = false
				startBtn.Enable()
				addBtn.Enable()
				clearBtn.Enable()
				if modeCalc {
					importHashBtn.Disable()
				} else {
					importHashBtn.Enable()
				}
				saveBtn.Enable()
				hashEntry.Enable()

				var errCount int
				for _, r := range results {
					if r.err != nil {
						errCount++
					}
				}
				if errCount > 0 {
					dialog.ShowInformation("警告", fmt.Sprintf("有 %d 个文件读取失败，请查看结果中的 ⚠️ 标记", errCount), w)
				}
			})
		}()
	}

	saveBtn.OnTapped = func() {
		if len(results) == 0 {
			dialog.ShowInformation("提示", "没有结果可保存", w)
			return
		}
		algoIdx := getAlgoIdx(algoNames, algoSelect.Selected)
		algo := &algorithms[algoIdx]
		algoName := algo.Name

		saveDialog := dialog.NewFileSave(func(writer fyne.URIWriteCloser, err error) {
			if err != nil || writer == nil {
				return
			}
			path := writer.URI().Path()
			path = filepath.FromSlash(path)
			writer.Close()

			var exportErr error
			if modeCalc {
				exportErr = exportCalculateMode(results, algoName, path)
			} else {
				exportErr = exportVerifyMode(results, algoName, path, currentHashSet)
			}
			if exportErr != nil {
				dialog.ShowError(exportErr, w)
			} else {
				dialog.ShowInformation("成功", fmt.Sprintf("已保存至 %s", path), w)
			}
		}, w)
		saveDialog.SetFileName(fmt.Sprintf("hash_%s.csv", time.Now().Format("20060102_150405")))
		saveDialog.SetFilter(storage.NewExtensionFileFilter([]string{".csv"}))
		saveDialog.Show()
	}

	topBar := container.NewHBox(
		widget.NewLabel("算法"),
		algoSelect,
		widget.NewLabel("模式"),
		modeRadio,
		importHashBtn,
	)

	leftBottom := container.NewVBox(
		container.NewAdaptiveGrid(2, addBtn, clearBtn),
		busy,
		container.NewBorder(nil, nil, nil, progressStatus, progress),
		container.NewAdaptiveGrid(2, startBtn, saveBtn),
	)
	leftArea := container.NewBorder(fileHeader, leftBottom, nil, nil, emptyHintContainer)

	rightBottom := container.NewBorder(
		resultHeader,
		nil, nil, nil,
		container.NewScroll(resultLabel),
	)
	rightSplit := container.NewVSplit(hashEntryContainer, rightBottom)
	rightSplit.SetOffset(0.4)

	mainSplit := container.NewHSplit(leftArea, rightSplit)
	mainSplit.SetOffset(0.38)

	content := container.NewBorder(
		container.NewVBox(topBar, widget.NewSeparator()),
		nil, nil, nil,
		mainSplit,
	)

	w.SetContent(content)
	w.ShowAndRun()
}