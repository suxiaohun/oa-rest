package utils

import (
	"errors"
	"fmt"
	"log"
	"strings"

	"baliance.com/gooxml/document"
)

func GenWord(content, path string) error {
	doc := document.New()

	// 按行分割内容
	lines := strings.Split(content, "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		// 创建新段落
		para := doc.AddParagraph()

		// 根据内容特征设置样式
		switch {
		case strings.HasPrefix(line, "**") && strings.HasSuffix(line, "**"):
			// 标题样式
			run := para.AddRun()
			run.AddText(strings.Trim(line, "**"))
			run.Properties().SetBold(true)
			run.Properties().SetSize(16) // 设置字体大小

		case strings.HasPrefix(line, "###"):
			// 三级标题
			run := para.AddRun()
			run.AddText(strings.TrimPrefix(line, "### "))
			run.Properties().SetBold(true)
			run.Properties().SetSize(14)

		case strings.HasPrefix(line, "##"):
			// 二级标题
			run := para.AddRun()
			run.AddText(strings.TrimPrefix(line, "## "))
			run.Properties().SetBold(true)
			run.Properties().SetSize(16)

		case strings.HasPrefix(line, "#"):
			// 一级标题
			run := para.AddRun()
			run.AddText(strings.TrimPrefix(line, "# "))
			run.Properties().SetBold(true)
			run.Properties().SetSize(18)

		case strings.HasPrefix(line, "-"):
			// 列表项
			run := para.AddRun()
			run.AddText("• " + strings.TrimPrefix(line, "- "))
			run.Properties().SetSize(12)

		case strings.HasPrefix(line, "|"):
			// 表格行 - 简单处理
			run := para.AddRun()
			run.AddText(line)
			run.Properties().SetSize(11)

		case line == "---":
			// 分割线
			//para.Properties().SetBorderBottom(1, document.BorderStyleSingle, "000000")
			//run := para.AddRun()
			//run.AddText(line)
			//run.Properties().SetSize(11)
		default:
			// 普通正文
			run := para.AddRun()
			run.AddText(line)
			run.Properties().SetSize(12)
		}

		// 段落间距
		//para.Properties().SetSpacingAfter(0.2 * document.Inch)
	}

	// 保存文档
	err := doc.SaveToFile(path)
	if err != nil {
		return errors.New(fmt.Sprintf("保存文档失败: %s", err.Error()))
	}

	log.Println("Word文档生成成功！")
	return nil
}
