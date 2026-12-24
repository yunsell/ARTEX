package report

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Autumn-27/artex/db"
)

func useKorean(t *testing.T) {
	t.Helper()
	if !SetLanguage("ko-KR") {
		t.Fatal("ko-KR not accepted")
	}
	t.Cleanup(func() { SetLanguage("") })
}

func TestSetLanguage(t *testing.T) {
	t.Cleanup(func() { SetLanguage("") })
	for lang, want := range map[string]string{"": "Critical", "en": "Critical", " KO ": "치명", "ko-KR": "치명"} {
		if !SetLanguage(lang) || tr("Critical") != want {
			t.Errorf("SetLanguage(%q): tr = %q, want %q", lang, tr("Critical"), want)
		}
	}
	if SetLanguage("xx") || tr("Critical") != "Critical" {
		t.Error("an unknown language must report false and render English")
	}
}

// Every string passed to tr has a Korean text, with the same format verbs in
// the same order; a missing or reordered verb would print %!s in a report.
func TestKoreanTextIsComplete(t *testing.T) {
	verbs := regexp.MustCompile(`%[a-z%]|\{[a-z]+\}`)
	for en, ko := range koText {
		if a, b := verbs.FindAllString(en, -1), verbs.FindAllString(ko, -1); strings.Join(a, " ") != strings.Join(b, " ") {
			t.Errorf("verbs differ: %q -> %q", en, ko)
		}
		if strings.HasPrefix(en, "\n") != strings.HasPrefix(ko, "\n") || len(en)-len(strings.TrimRight(en, "\n")) != len(ko)-len(strings.TrimRight(ko, "\n")) {
			t.Errorf("line breaks differ: %q -> %q", en, ko)
		}
	}
	for _, file := range []string{"report.go", "quality.go", "findings.go"} {
		src, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		f, err := parser.ParseFile(token.NewFileSet(), file, src, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || len(call.Args) != 1 {
				return true
			}
			if id, ok := call.Fun.(*ast.Ident); !ok || id.Name != "tr" {
				return true
			}
			if lit, ok := call.Args[0].(*ast.BasicLit); ok {
				if s, _ := strconv.Unquote(lit.Value); koText[s] == "" {
					t.Errorf("%s: no Korean text for %q", file, s)
				}
			}
			return true
		})
	}
	for _, s := range severities {
		if koText[s] == "" {
			t.Errorf("no Korean text for severity %q", s)
		}
	}
	for _, s := range []string{"", db.VerificationVerified, db.VerificationBlocked, db.VerificationNotAssessed, db.VerificationFalsePositive} {
		if koText[verificationLabel(s)] == "" {
			t.Errorf("no Korean text for verification %q", s)
		}
	}
}

func TestKoreanReports(t *testing.T) {
	useKorean(t)
	now := time.Date(2026, 12, 24, 15, 0, 0, 0, time.UTC)
	c := db.CoverageCompletenessFor("timeout", false, false, false)
	task := Markdown(Input{
		Title: "주문 관리", Goal: "Check http://app.test", GeneratedAt: now, AssetCounts: map[string]int{"service": 2},
		Findings: []*db.Node{{ID: 1, Payload: []byte(`{"name":"주문 조회 IDOR","vulnclass":"idor","severity":"high","summary":"요약문","status":"confirmed","evidence":{"poc":"GET /orders/2 -> 200 OK"}}`)}},
		Quality:  map[int64]db.FindingQuality{1: {FindingMeta: db.FindingMeta{ID: 7}, VerificationStatus: db.VerificationVerified, PoeLevel: 3}},
		Coverage: &db.CoverageLedger{Completeness: &c, Gaps: []db.CoverageGap{{Kind: db.GapMissingEvidence, RiskArea: "idor"}}},
	})
	f := &db.DBFinding{ID: 7, Name: "주문 조회 IDOR", VulnClass: "idor", Severity: "high", Summary: "요약문", Status: "pending", CreatedAt: now, Report: "## 개요\n\n본문"}
	export, single, csv := FindingsMarkdown([]*db.DBFinding{f}, now), SingleFindingMarkdown(f, now), string(FindingsCSV([]*db.DBFinding{f}))
	for name, doc := range map[string]struct {
		text string
		want []string
	}{
		"task": {task, []string{"# 침투 테스트 보고서 — 주문 관리", "- **작업 목표**: Check http://app.test", "- 자산: 서비스 2", "| 높음 | 1 |", "**검증**: 검증됨 1",
			"### 1. [높음] 주문 조회 IDOR", "- **상태**: 확인됨", "GET /orders/2 -> 200 OK", "- **완료 상태**: 시간 초과. 점검이 완료되지 않았습니다(시간 초과).", "- 증거 누락 idor"}},
		"export": {export, []string{"# 취약점 요약 보고서", "- **전체 취약점**: 1", "- **상태**: 대기 중", "**상세 보고서:**"}},
		"single": {single, []string{"# [높음] 주문 조회 IDOR", "- **보고 단계**: 없음", "## 상세 보고서"}},
		"csv":    {csv, []string{"ID,이름,유형,심각도,상태", ",idor,높음,대기 중,없음,"}},
	} {
		for _, want := range doc.want {
			if !strings.Contains(doc.text, want) {
				t.Errorf("%s: missing %q in\n%s", name, want, doc.text)
			}
		}
		if strings.Contains(doc.text, "%!") {
			t.Errorf("%s: broken format in\n%s", name, doc.text)
		}
	}
	if got := FindingFilename(f); got != "high_주문_조회_IDOR_7.md" {
		t.Errorf("filename = %q", got)
	}
}
