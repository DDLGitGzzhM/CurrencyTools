package export

import (
	"fmt"
	"path/filepath"
	"time"

	"github.com/gzm/CurrencyTools/internal/storage"
	"github.com/xuri/excelize/v2"
)

type Exporter struct {
	exportPath string
}

func NewExporter(exportPath string) *Exporter {
	return &Exporter{
		exportPath: exportPath,
	}
}

func (e *Exporter) ExportToExcel(articles []storage.Article) (string, error) {
	// 创建新的Excel文件
	f := excelize.NewFile()
	defer func() {
		if err := f.Close(); err != nil {
			fmt.Printf("Failed to close Excel file: %v\n", err)
		}
	}()

	// 创建工作表
	sheetName := "Articles"
	index, err := f.NewSheet(sheetName)
	if err != nil {
		return "", fmt.Errorf("failed to create sheet: %w", err)
	}
	f.SetActiveSheet(index)

	// 设置表头
	headers := []string{"标题", "作者", "发布时间", "内容", "链接", "AI分析"}
	for i, header := range headers {
		cell := fmt.Sprintf("%c1", 'A'+i)
		if err := f.SetCellValue(sheetName, cell, header); err != nil {
			return "", fmt.Errorf("failed to set header: %w", err)
		}
	}

	// 设置列宽
	columnWidths := map[string]float64{
		"A": 40, // 标题
		"B": 15, // 作者
		"C": 20, // 发布时间
		"D": 60, // 内容
		"E": 40, // 链接
		"F": 60, // AI分析
	}
	for col, width := range columnWidths {
		if err := f.SetColWidth(sheetName, col, col, width); err != nil {
			return "", fmt.Errorf("failed to set column width: %w", err)
		}
	}

	// 写入数据
	for i, article := range articles {
		row := i + 2 // 从第二行开始写入数据
		values := []interface{}{
			article.Title,
			article.Author,
			article.PostTime.Format("2006-01-02 15:04:05"),
			article.Content,
			article.URL,
			article.Analysis,
		}

		for j, value := range values {
			cell := fmt.Sprintf("%c%d", 'A'+j, row)
			if err := f.SetCellValue(sheetName, cell, value); err != nil {
				return "", fmt.Errorf("failed to set cell value: %w", err)
			}
		}
	}

	// 生成文件名
	filename := fmt.Sprintf("articles_%s.xlsx", time.Now().Format("20060102_150405"))
	filepath := filepath.Join(e.exportPath, filename)

	// 保存文件
	if err := f.SaveAs(filepath); err != nil {
		return "", fmt.Errorf("failed to save Excel file: %w", err)
	}

	return filepath, nil
}
