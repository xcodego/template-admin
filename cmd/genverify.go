package main

import (
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// 只匹配 VerifyApis 自身（字符串元素），避免吞掉后面的 type 声明。
var reVerifyApisVar = regexp.MustCompile(
	`// VerifyApis 需要请求头 Verify-Code 的接口路径，由 api\.yaml 的 @验证码 生成。\n` +
		`var VerifyApis = \[\]string\{(?:\n\t"[^"]*",)*\n\}` +
		`|` +
		`// VerifyApis 需要请求头 Verify-Code 的接口路径，由 api\.yaml 的 @验证码 生成。\n` +
		`var VerifyApis = \[\]string\{\}`,
)

// writeVerifyApis 把带 @验证码 的接口写入 service/app/app.go 的 VerifyApis。
func writeVerifyApis(rootDir string, apis []apiItem) {
	var paths []string
	seen := map[string]struct{}{}
	for _, api := range apis {
		if !api.NeedVerify {
			continue
		}
		route := "/" + api.Path1 + "/" + api.Path2
		if _, ok := seen[route]; ok {
			continue
		}
		seen[route] = struct{}{}
		paths = append(paths, route)
	}

	var block strings.Builder
	block.WriteString("// VerifyApis 需要请求头 Verify-Code 的接口路径，由 api.yaml 的 @验证码 生成。\n")
	block.WriteString("var VerifyApis = []string{\n")
	for _, p := range paths {
		fmt.Fprintf(&block, "\t%q,\n", p)
	}
	block.WriteString("}")

	path := filepath.Join(rootDir, "service", "app", "app.go")
	src, err := os.ReadFile(path)
	if err != nil {
		panic(fmt.Errorf("read %s: %w", path, err))
	}
	out := string(src)
	if reVerifyApisVar.MatchString(out) {
		out = reVerifyApisVar.ReplaceAllString(out, block.String())
	} else {
		const marker = ")\n\n"
		idx := strings.Index(out, marker)
		if idx < 0 {
			panic(fmt.Errorf("%s: cannot find import end to insert VerifyApis", path))
		}
		insertAt := idx + len(marker)
		out = out[:insertAt] + block.String() + "\n\n" + out[insertAt:]
	}

	formatted, err := format.Source([]byte(out))
	if err != nil {
		panic(fmt.Errorf("format %s: %w\n----\n%s", path, err, out))
	}
	if err := os.WriteFile(path, formatted, 0o644); err != nil {
		panic(fmt.Errorf("write %s: %w", path, err))
	}

	legacy := filepath.Join(rootDir, "svc", "verify_apis.go")
	if fileExists(legacy) {
		_ = os.Remove(legacy)
	}
}
