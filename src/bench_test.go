package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func BenchmarkScanTextFile(b *testing.B) {
	cfg := defaultConfig()
	terms := compileTermMatchers(nil)
	var sb strings.Builder
	sb.WriteString("---\nname: bench-skill\ndescription: Benchmark skill fixture.\n---\n")
	for i := 0; i < 200; i++ {
		fmt.Fprintf(&sb, "Line %d: clean documentation referencing 127.0.0.1 and /path/to/file -> result %d.\n", i, i)
	}
	content := sb.String()

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = scanTextFile("SKILL.md", content, cfg, terms)
	}
}

func BenchmarkFindEmojiRune(b *testing.B) {
	line := "繁體中文長段落測試：零依賴跨平台工具 → 驗證結果 ✓ 數學公式 α ≤ β ± 0.01 (127.0.0.1:8080)"
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = findEmojiRune(line)
	}
}

func BenchmarkRunRepo50Files(b *testing.B) {
	dir := b.TempDir()
	for _, rel := range ossSkillRequiredFiles {
		full := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			b.Fatal(err)
		}
		if err := os.WriteFile(full, []byte("clean portfolio doc\n"), 0o644); err != nil {
			b.Fatal(err)
		}
	}
	for i := 0; i < 44; i++ {
		p := filepath.Join(dir, "src", fmt.Sprintf("file_%02d.go", i))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			b.Fatal(err)
		}
		src := fmt.Sprintf("package app\n// file %d\nfunc fn%d() string { return \"127.0.0.1\" }\n", i, i)
		if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
			b.Fatal(err)
		}
	}

	opts := Options{
		Root:       dir,
		Profile:    ProfileOSSSkill,
		ProfileSet: true,
		GitLog:     false,
		GitLogSet:  true,
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rep, err := Run(opts)
		if err != nil || !rep.Passed {
			b.Fatalf("unexpected failure: err=%v passed=%v", err, rep.Passed)
		}
	}
}

func BenchmarkScanTextFilePII(b *testing.B) {
	cfg := defaultConfig()
	terms := compileTermMatchers([]string{"internal-term-a", "internal-term-b"})
	var sb strings.Builder
	for i := 0; i < 100; i++ {
		fmt.Fprintf(&sb, "Draft line %d: git@github.com:AcaiHi/designing-skills.git contact user@example.com on 2026-12-14 (v1.1.0).\n", i)
	}
	content := sb.String()

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = scanTextFileWithOptions("draft.md", content, cfg, terms, scanOptions{pii: true, fileMode: true})
	}
}
