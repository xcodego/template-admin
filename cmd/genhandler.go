package main

import (
	"fmt"
	"go/ast"
	"go/format"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// ensureHandlerFile 解析已有 handler：只补缺失路由/方法；文件不存在才新建。
// 已存在方法体不改写，仅按 api.yaml 同步 @Tags / @Summary。
func ensureHandlerFile(fset *token.FileSet, rootDir, module, name string, apis []apiItem) {
	if len(apis) == 0 {
		return
	}
	namex := upperFirst(name)
	dir := filepath.Join(rootDir, "handler", name)
	ensureDir(dir)
	path := filepath.Join(dir, name+".go")

	if !fileExists(path) {
		writeNewHandlerFile(path, module, name, namex, apis)
		return
	}

	file, err := parseGoFile(fset, path)
	if err != nil {
		panic(fmt.Errorf("parse %s: %w", path, err))
	}
	handlerType := namex + "Handler"
	serviceAlias := name + "Service"

	startFn := findFunc(file, handlerType, "Start")
	var missingRoutes []apiItem
	var missingMethods []apiItem
	needVerifyImport := false
	for _, api := range apis {
		methodName := lowerFirst(api.Path2)
		route := "/" + api.Path1 + "/" + api.Path2
		if startFn == nil || !handlerHasRoute(startFn, route) {
			missingRoutes = append(missingRoutes, api)
		}
		if !hasFunc(file, handlerType, methodName) {
			missingMethods = append(missingMethods, api)
			if api.NeedVerify {
				needVerifyImport = true
			}
		}
	}

	src, err := os.ReadFile(path)
	if err != nil {
		panic(fmt.Errorf("read %s: %w", path, err))
	}
	out := string(src)
	changed := false

	if synced, ok := syncHandlerSwaggerComments(fset, out, file, handlerType, apis); ok {
		out = synced
		changed = true
	}

	if needVerifyImport {
		out = ensureHandlerVerifyImports(out)
		changed = true
	}

	if len(missingRoutes) > 0 {
		if startFn == nil {
			panic(fmt.Errorf("%s: Start() not found, cannot register routes", path))
		}
		// import / 注释变更后 Pos 可能失效，按当前 out 重新 parse 再插路由。
		fset2 := token.NewFileSet()
		file2, err := parseGoFileSrc(fset2, path, out)
		if err != nil {
			panic(fmt.Errorf("reparse handler after import: %w", err))
		}
		startFn = findFunc(file2, handlerType, "Start")
		out = insertHandlerRoutes(fset2, out, startFn, missingRoutes)
		changed = true
	}
	if len(missingMethods) > 0 {
		if !strings.HasSuffix(out, "\n") {
			out += "\n"
		}
		var b strings.Builder
		b.WriteString(out)
		for _, api := range missingMethods {
			b.WriteByte('\n')
			b.WriteString(swaggerCommentBlock(api, serviceAlias))
			b.WriteString(defaultHandlerMethodSource(api, namex, serviceAlias))
			b.WriteByte('\n')
		}
		out = b.String()
		changed = true
	}

	if !changed {
		return
	}

	formatted, err := format.Source([]byte(out))
	if err != nil {
		panic(fmt.Errorf("format handler %s: %w\n----\n%s", name, err, out))
	}
	if err := os.WriteFile(path, formatted, 0o644); err != nil {
		panic(fmt.Errorf("write %s: %w", path, err))
	}
}

// syncHandlerSwaggerComments 按 api.yaml 同步已有方法上的 codegen:deletable / @Tags / @Summary，不改方法体。
// 会合并函数上方被空行拆开的注释块，并去掉重复的 codegen:deletable。
func syncHandlerSwaggerComments(fset *token.FileSet, src string, file *ast.File, handlerType string, apis []apiItem) (string, bool) {
	type spanReplace struct {
		start, end int
		text       string
	}
	var replaces []spanReplace
	for _, api := range apis {
		fn := findFunc(file, handlerType, lowerFirst(api.Path2))
		if fn == nil {
			continue
		}
		fnStart := fset.Position(fn.Pos()).Offset
		if fnStart < 0 || fnStart > len(src) {
			continue
		}
		start, end := leadingCommentBlock(src, fnStart)
		doc := ""
		if start < end {
			doc = src[start:end]
		}
		next := doc
		if rewritten, ok := rewriteSwaggerTagsSummary(doc, api.Category, api.Desc); ok {
			next = rewritten
		}
		next = normalizeCodegenDeletableDoc(next)
		if next == doc {
			continue
		}
		replaces = append(replaces, spanReplace{start: start, end: end, text: next})
	}
	if len(replaces) == 0 {
		return src, false
	}
	// 从后往前替换，避免偏移失效。
	for i := len(replaces) - 1; i >= 0; i-- {
		r := replaces[i]
		src = src[:r.start] + r.text + src[r.end:]
	}
	return src, true
}

func rewriteSwaggerTagsSummary(doc, category, desc string) (string, bool) {
	if !strings.Contains(doc, "// @Router") {
		return doc, false
	}
	lines := strings.Split(doc, "\n")
	tagsLine := "// @Tags " + category
	summaryLine := "// @Summary " + desc
	hasTags := false
	hasSummary := false
	changed := false
	for i, line := range lines {
		trim := strings.TrimSpace(line)
		if strings.HasPrefix(trim, "// @Tags ") || trim == "// @Tags" {
			hasTags = true
			if trim != tagsLine {
				lines[i] = tagsLine
				changed = true
			}
			continue
		}
		if strings.HasPrefix(trim, "// @Summary ") || trim == "// @Summary" {
			hasSummary = true
			if trim != summaryLine {
				lines[i] = summaryLine
				changed = true
			}
		}
	}
	if !hasTags || !hasSummary {
		var out []string
		for _, line := range lines {
			out = append(out, line)
			trim := strings.TrimSpace(line)
			if strings.HasPrefix(trim, "// @Router ") {
				if !hasTags {
					out = append(out, tagsLine)
					changed = true
				}
				if !hasSummary {
					out = append(out, summaryLine)
					changed = true
				}
			}
		}
		lines = out
	}
	if !changed {
		return doc, false
	}
	return strings.Join(lines, "\n"), true
}

func writeNewHandlerFile(path, module, name, namex string, apis []apiItem) {
	serviceAlias := name + "Service"
	needVerify := false
	for _, api := range apis {
		if api.NeedVerify {
			needVerify = true
			break
		}
	}

	var b strings.Builder
	fmt.Fprintf(&b, "package %sHandler\n\n", name)
	b.WriteString("import (\n")
	if needVerify {
		b.WriteString("\t\"app/gconst\"\n")
		b.WriteString("\t\"context\"\n")
	}
	fmt.Fprintf(&b, "\t%q\n", module+"/errcode")
	fmt.Fprintf(&b, "\t%q\n", module+"/repo")
	fmt.Fprintf(&b, "\t%s %q\n", serviceAlias, module+"/service/"+name)
	fmt.Fprintf(&b, "\t%q\n", module+"/svc")
	b.WriteString("\t\"net/http\"\n\n")
	b.WriteString("\t\"github.com/gin-gonic/gin\"\n")
	if needVerify {
		b.WriteString("\t\"github.com/xcodego/shark/sharkverify\"\n")
	}
	b.WriteString(")\n\n")

	fmt.Fprintf(&b, "type %sHandler struct {\n", namex)
	b.WriteString("\tsvc     *svc.Context\n")
	fmt.Fprintf(&b, "\tservice *%s.%sService\n", serviceAlias, namex)
	b.WriteString("}\n\n")

	fmt.Fprintf(&b, "func New%sHandler(svc *svc.Context, repo *repo.Repo) *%sHandler {\n", namex, namex)
	fmt.Fprintf(&b, "\treturn &%sHandler{\n", namex)
	b.WriteString("\t\tsvc:     svc,\n")
	fmt.Fprintf(&b, "\t\tservice: %s.New%sService(svc, repo),\n", serviceAlias, namex)
	b.WriteString("\t}\n}\n\n")

	fmt.Fprintf(&b, "func (h *%sHandler) Start() {\n", namex)
	for _, api := range apis {
		fmt.Fprintf(&b, "\th.svc.Router.POST(\"/%s/%s\", h.%s)\n", api.Path1, api.Path2, lowerFirst(api.Path2))
	}
	b.WriteString("}\n")

	for _, api := range apis {
		b.WriteByte('\n')
		b.WriteString(swaggerCommentBlock(api, serviceAlias))
		b.WriteString(defaultHandlerMethodSource(api, namex, serviceAlias))
		b.WriteByte('\n')
	}

	formatted, err := format.Source([]byte(b.String()))
	if err != nil {
		panic(fmt.Errorf("format new handler %s: %w\n----\n%s", name, err, b.String()))
	}
	if err := os.WriteFile(path, formatted, 0o644); err != nil {
		panic(fmt.Errorf("write %s: %w", path, err))
	}
}

func handlerHasRoute(startFn *ast.FuncDecl, route string) bool {
	if startFn == nil || startFn.Body == nil {
		return false
	}
	for _, stmt := range startFn.Body.List {
		existing, ok := routePathFromStmt(stmt)
		if ok && existing == route {
			return true
		}
	}
	return false
}

// insertHandlerRoutes 在 Start() 函数体结束前插入缺失路由，避免 AST 重打导致注释错挂。
func insertHandlerRoutes(fset *token.FileSet, src string, startFn *ast.FuncDecl, apis []apiItem) string {
	if startFn == nil || startFn.Body == nil {
		panic("Start() has no body")
	}
	rbrace := fset.Position(startFn.Body.Rbrace).Offset
	if rbrace <= 0 || rbrace > len(src) {
		panic("invalid Start() body end position")
	}
	var b strings.Builder
	for _, api := range apis {
		fmt.Fprintf(&b, "\th.svc.Router.POST(\"/%s/%s\", h.%s)\n", api.Path1, api.Path2, lowerFirst(api.Path2))
	}
	return src[:rbrace] + b.String() + src[rbrace:]
}

func swaggerCommentBlock(api apiItem, serviceAlias string) string {
	route := "/" + api.Path1 + "/" + api.Path2
	reqType := api.Path2 + "Req"
	respType := api.Path2 + "Resp"
	var b strings.Builder
	b.WriteString(codegenDeletableComment + "\n")
	fmt.Fprintf(&b, "// @Router %s [post]\n", route)
	fmt.Fprintf(&b, "// @Tags %s\n", api.Category)
	fmt.Fprintf(&b, "// @Summary %s\n", api.Desc)
	b.WriteString("// @Security ApiKeyAuth\n")
	if api.NeedVerify {
		b.WriteString("// @Param Verify-Code header string true \"谷歌验证码\"\n")
	}
	fmt.Fprintf(&b, "// @Param body body %s.%s true \"请求参数\"\n", serviceAlias, reqType)
	fmt.Fprintf(&b, "// @Success 200 {object} %s.%s \"响应数据\"\n", serviceAlias, respType)
	return b.String()
}

func defaultHandlerMethodSource(api apiItem, namex, serviceAlias string) string {
	methodName := lowerFirst(api.Path2)
	reqType := api.Path2 + "Req"
	var b strings.Builder
	fmt.Fprintf(&b, "func (h *%sHandler) %s(c *gin.Context) {\n", namex, methodName)
	fmt.Fprintf(&b, "\tvar req %s.%s\n", serviceAlias, reqType)
	b.WriteString("\tif err := c.ShouldBindJSON(&req); err != nil {\n")
	b.WriteString("\t\tc.JSON(http.StatusOK, errcode.InvalidParams.WithData(err.Error()))\n")
	b.WriteString("\t\treturn\n")
	b.WriteString("\t}\n")
	b.WriteString("\tctx := c.Request.Context()\n")
	if api.NeedVerify {
		b.WriteString("\ttk, _ := c.Get(gconst.Token)\n")
		b.WriteString("\ttoken := tk.(*svc.Token)\n")
		b.WriteString("\tctx = context.WithValue(ctx, gconst.Token, token)\n")
		b.WriteString("\tVerifyCode := c.Request.Header.Get(\"Verify-Code\")\n")
		b.WriteString("\tif len(VerifyCode) == 0 {\n")
		b.WriteString("\t\tc.Error(errcode.VerifyCodeError.WithData(\"未填写验证码\"))\n")
		b.WriteString("\t\treturn\n")
		b.WriteString("\t}\n")
		b.WriteString("\tif len(token.VerifySecret) > 0 && h.svc.Env == gconst.Prod && !sharkverify.VerifyCode(token.VerifySecret, VerifyCode) {\n")
		b.WriteString("\t\tc.Error(errcode.VerifyCodeError.WithData(\"验证码错误\"))\n")
		b.WriteString("\t\treturn\n")
		b.WriteString("\t}\n")
	}
	fmt.Fprintf(&b, "\tresp, err := h.service.%s(ctx, &req)\n", api.Path2)
	b.WriteString("\tif err != nil {\n")
	b.WriteString("\t\tc.Error(err)\n")
	b.WriteString("\t\treturn\n")
	b.WriteString("\t}\n")
	b.WriteString("\tc.JSON(http.StatusOK, errcode.Success.WithData(resp))\n")
	b.WriteString("}")
	return b.String()
}

// ensureHandlerVerifyImports 在已有 handler 源码中补齐验证码相关 import。
func ensureHandlerVerifyImports(src string) string {
	need := []struct {
		path  string
		alias string
	}{
		{path: "app/gconst"},
		{path: "context"},
		{path: "github.com/xcodego/shark/sharkverify"},
	}
	for _, n := range need {
		quoted := strconv.Quote(n.path)
		if strings.Contains(src, quoted) {
			continue
		}
		src = insertImportLine(src, quoted)
	}
	return src
}

func insertImportLine(src, quotedPath string) string {
	const marker = "import ("
	idx := strings.Index(src, marker)
	if idx < 0 {
		// 单行 import 少见；直接在 package 后插一块。
		lines := strings.SplitN(src, "\n", 2)
		if len(lines) < 2 {
			return src
		}
		return lines[0] + "\n\nimport (\n\t" + quotedPath + "\n)\n" + lines[1]
	}
	insertAt := idx + len(marker)
	return src[:insertAt] + "\n\t" + quotedPath + src[insertAt:]
}
