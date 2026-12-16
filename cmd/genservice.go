package main

import (
	"fmt"
	"go/ast"
	"go/format"
	"go/token"
	"os"
	"path/filepath"
	"strings"
)

func ensureServiceSkeleton(fset *token.FileSet, rootDir, module, name, namex string) {
	dir := filepath.Join(rootDir, "service", name)
	ensureDir(dir)
	path := filepath.Join(dir, name+".go")
	if fileExists(path) {
		return
	}

	pkg := name + "Service"
	svcType := namex + "Service"
	file := &ast.File{
		Name: ast.NewIdent(pkg),
		Decls: []ast.Decl{
			importDecl(
				namedImport("", "context"),
				namedImport("", module+"/repo"),
				namedImport("", module+"/svc"),
			),
			typeDecl(&ast.TypeSpec{
				Name: ast.NewIdent(svcType),
				Type: &ast.StructType{
					Fields: &ast.FieldList{
						List: []*ast.Field{
							field([]string{"svc"}, ptr(sel(ast.NewIdent("svc"), "Context"))),
							field([]string{"repo"}, ptr(sel(ast.NewIdent("repo"), "Repo"))),
						},
					},
				},
			}),
			&ast.FuncDecl{
				Name: ast.NewIdent("New" + svcType),
				Type: &ast.FuncType{
					Params: &ast.FieldList{List: []*ast.Field{
						field([]string{"svc"}, ptr(sel(ast.NewIdent("svc"), "Context"))),
						field([]string{"repo"}, ptr(sel(ast.NewIdent("repo"), "Repo"))),
					}},
					Results: &ast.FieldList{List: []*ast.Field{
						{Type: ptr(ast.NewIdent(svcType))},
					}},
				},
				Body: &ast.BlockStmt{List: []ast.Stmt{
					&ast.ReturnStmt{Results: []ast.Expr{
						&ast.UnaryExpr{
							Op: token.AND,
							X: &ast.CompositeLit{
								Type: ast.NewIdent(svcType),
								Elts: []ast.Expr{
									&ast.KeyValueExpr{Key: ast.NewIdent("svc"), Value: ast.NewIdent("svc")},
									&ast.KeyValueExpr{Key: ast.NewIdent("repo"), Value: ast.NewIdent("repo")},
								},
							},
						},
					}},
				}},
			},
		},
	}
	if err := writeGoFile(fset, path, file); err != nil {
		panic(err)
	}
}

func ensureTypesSkeleton(fset *token.FileSet, rootDir, name string) {
	dir := filepath.Join(rootDir, "service", name)
	ensureDir(dir)
	path := filepath.Join(dir, "types.go")
	if fileExists(path) {
		return
	}
	file := &ast.File{
		Name:  ast.NewIdent(name + "Service"),
		Decls: nil,
	}
	if err := writeGoFile(fset, path, file); err != nil {
		panic(err)
	}
}

func ensureReqResp(fset *token.FileSet, rootDir, name, path2 string) {
	path := filepath.Join(rootDir, "service", name, "types.go")
	file, err := parseGoFile(fset, path)
	if err != nil {
		panic(fmt.Errorf("parse %s: %w", path, err))
	}
	reqName := path2 + "Req"
	respName := path2 + "Resp"
	changed := false
	if !hasType(file, reqName) {
		appendDecl(file, typeDecl(emptyStruct(reqName)))
		changed = true
	}
	if !hasType(file, respName) {
		appendDecl(file, typeDecl(emptyStruct(respName)))
		changed = true
	}
	if !changed {
		return
	}
	if err := writeGoFile(fset, path, file); err != nil {
		panic(err)
	}
}

// ensureServiceMethod 解析已有 service：已存在则只补 codegen:deletable；缺失才追加空壳。
func ensureServiceMethod(fset *token.FileSet, rootDir, name, namex, path2 string) {
	path := filepath.Join(rootDir, "service", name, name+".go")
	file, err := parseGoFile(fset, path)
	if err != nil {
		panic(fmt.Errorf("parse %s: %w", path, err))
	}
	svcType := namex + "Service"
	if hasFunc(file, svcType, path2) {
		syncServiceDeletableMarker(fset, path, file, svcType, path2)
		return
	}

	src, err := os.ReadFile(path)
	if err != nil {
		panic(fmt.Errorf("read %s: %w", path, err))
	}
	out := string(src)
	if !strings.HasSuffix(out, "\n") {
		out += "\n"
	}
	out += "\n" + defaultServiceMethodSource(namex, path2) + "\n"
	formatted, err := format.Source([]byte(out))
	if err != nil {
		panic(fmt.Errorf("format service %s: %w\n----\n%s", name, err, out))
	}
	if err := os.WriteFile(path, formatted, 0o644); err != nil {
		panic(fmt.Errorf("write %s: %w", path, err))
	}
}

func defaultServiceMethodSource(namex, path2 string) string {
	var b strings.Builder
	b.WriteString(codegenDeletableComment + "\n")
	fmt.Fprintf(&b, "func (s *%sService) %s(ctx context.Context, req *%sReq) (*%sResp, error) {\n", namex, path2, path2, path2)
	fmt.Fprintf(&b, "\treturn &%sResp{}, nil\n", path2)
	b.WriteString("}")
	return b.String()
}

// syncServiceDeletableMarker 给已有且仍在 api.yaml 中的 service 方法补上/去重 codegen:deletable。
func syncServiceDeletableMarker(fset *token.FileSet, path string, file *ast.File, svcType, path2 string) {
	fn := findFunc(file, svcType, path2)
	if fn == nil {
		return
	}
	src, err := os.ReadFile(path)
	if err != nil {
		panic(fmt.Errorf("read %s: %w", path, err))
	}
	out := string(src)
	fnStart := fset.Position(fn.Pos()).Offset
	if fnStart < 0 || fnStart > len(out) {
		return
	}
	start, end := leadingCommentBlock(out, fnStart)
	doc := ""
	if start < end {
		doc = out[start:end]
	}
	next := normalizeCodegenDeletableDoc(doc)
	if next == doc {
		return
	}
	out = out[:start] + next + out[end:]
	formatted, err := format.Source([]byte(out))
	if err != nil {
		panic(fmt.Errorf("format service after marker %s: %w\n----\n%s", path, err, out))
	}
	if err := os.WriteFile(path, formatted, 0o644); err != nil {
		panic(fmt.Errorf("write %s: %w", path, err))
	}
}
