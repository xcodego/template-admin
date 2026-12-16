package main

import (
	"go/ast"
	"strings"
)

// codegenDeletableComment 标记「api.yaml 删除后可由 cmdbuild 自动移除」的函数。
// 手工辅助方法（如 tokenContext）不要写这条注释。
const codegenDeletableComment = "// codegen:deletable"

func funcHasCodegenDeletable(fn *ast.FuncDecl) bool {
	if fn == nil || fn.Doc == nil {
		return false
	}
	for _, c := range fn.Doc.List {
		if strings.Contains(c.Text, "codegen:deletable") {
			return true
		}
	}
	return false
}

// normalizeCodegenDeletableDoc 去掉注释块内空行，保证顶部只有一条 codegen:deletable。
func normalizeCodegenDeletableDoc(doc string) string {
	lines := strings.Split(doc, "\n")
	out := make([]string, 0, len(lines)+1)
	hasMarker := false
	for _, line := range lines {
		trim := strings.TrimSpace(line)
		if trim == "" {
			continue
		}
		if strings.Contains(trim, "codegen:deletable") {
			if hasMarker {
				continue
			}
			hasMarker = true
			out = append(out, codegenDeletableComment)
			continue
		}
		out = append(out, trim)
	}
	if !hasMarker {
		out = append([]string{codegenDeletableComment}, out...)
	}
	return strings.Join(out, "\n") + "\n"
}

// leadingCommentBlock 取函数上方连续的 // 注释与空行（含空行），便于合并重复标记。
// 返回区间为 [start, end)，end 对齐到函数所在行行首。
func leadingCommentBlock(src string, fnOffset int) (start, end int) {
	end = fnOffset
	for end > 0 && src[end-1] != '\n' {
		end--
	}
	start = end
	for start > 0 {
		prevEnd := start
		prevStart := start - 1
		for prevStart > 0 && src[prevStart-1] != '\n' {
			prevStart--
		}
		line := strings.TrimSpace(src[prevStart:prevEnd])
		if line == "" || strings.HasPrefix(line, "//") {
			start = prevStart
			continue
		}
		break
	}
	return start, end
}
