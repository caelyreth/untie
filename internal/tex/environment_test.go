package tex

import (
	"testing"

	"github.com/caelyreth/untie/ir"
	"github.com/caelyreth/untie/source"
)

func TestMatrixEnvironment(t *testing.T) {
	t.Parallel()

	result := parseTest(t, `\begin{matrix}a&b\\c&d\end{matrix}`, Options{})
	if len(result.Diagnostics) != 0 {
		t.Fatalf("diagnostics: %v", result.Diagnostics)
	}
	table := requireKind[*ir.Table](t, rowItems(t, result.Root)[0])
	if len(table.Rows) != 2 {
		t.Fatalf("rows = %d, want 2", len(table.Rows))
	}
	for i, row := range table.Rows {
		if len(row.Cells) != 2 {
			t.Errorf("row %d cells = %d, want 2", i, len(row.Cells))
		}
	}
}

func TestFencedMatrixAndArray(t *testing.T) {
	t.Parallel()

	result := parseTest(t, `\begin{pmatrix}1&2\\3&4\end{pmatrix}`, Options{})
	fenced := requireKind[*ir.Fenced](t, rowItems(t, result.Root)[0])
	if fenced.Open == nil || fenced.Close == nil {
		t.Fatal("missing matrix fences")
	}

	result = parseTest(t, `\begin{array}{|l|c|r|}a&b&c\end{array}`, Options{})
	table := requireKind[*ir.Table](t, rowItems(t, result.Root)[0])
	if len(table.Columns) != 3 || len(table.Vertical) != 4 {
		t.Errorf("columns = %d, vertical lines = %d", len(table.Columns), len(table.Vertical))
	}
}

func TestAlignedEnvironmentLowersToMultiline(t *testing.T) {
	t.Parallel()

	result := parseTest(t, `\begin{aligned}x&=1\\y&=2\end{aligned}`, Options{})
	if len(result.Diagnostics) != 0 {
		t.Fatalf("diagnostics: %v", result.Diagnostics)
	}
	multiline := requireKind[*ir.Multiline](t, rowItems(t, result.Root)[0])
	if len(multiline.Rows) != 2 {
		t.Fatalf("rows = %d, want 2", len(multiline.Rows))
	}
	if !multiline.Centered {
		t.Fatal("multiline is not centered")
	}
	if multiline.PairGap != defaultAlignedPairGap {
		t.Fatalf("aligned PairGap = %v, want %v", multiline.PairGap, defaultAlignedPairGap)
	}
	for i, row := range multiline.Rows {
		markers := 0
		for _, item := range row {
			if _, ok := item.(*ir.AlignMarker); ok {
				markers++
			}
		}
		if markers != 1 {
			t.Errorf("row %d has %d alignment markers, want 1", i, markers)
		}
	}
}

func TestAlignedVsAlignatPairGap(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		source  string
		wantGap ir.Length
	}{
		{"align", `\begin{align}a&=b&c&=d\end{align}`, defaultAlignedPairGap},
		{"align*", `\begin{align*}a&=b&c&=d\end{align*}`, defaultAlignedPairGap},
		{"aligned", `\begin{aligned}a&=b&c&=d\end{aligned}`, defaultAlignedPairGap},
		{"alignat", `\begin{alignat}{2}a&=b&c&=d\end{alignat}`, ir.Length{}},
		{"alignat*", `\begin{alignat*}{2}a&=b&c&=d\end{alignat*}`, ir.Length{}},
		{"alignedat", `\begin{alignedat}{2}a&=b&c&=d\end{alignedat}`, ir.Length{}},
		{"split", `\begin{split}a&=b\\c&=d\end{split}`, ir.Length{}},
		{"gather*", `\begin{gather*}a=b\\c=d\end{gather*}`, ir.Length{}},
	}
	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			result := parseTest(t, tc.source, Options{})
			if len(result.Diagnostics) != 0 {
				t.Fatalf("diagnostics: %v", result.Diagnostics)
			}
			multiline := requireKind[*ir.Multiline](t, rowItems(t, result.Root)[0])
			if multiline.PairGap != tc.wantGap {
				t.Fatalf("%s PairGap = %v, want %v", tc.name, multiline.PairGap, tc.wantGap)
			}
		})
	}
}

func TestEnvironmentRecovery(t *testing.T) {
	t.Parallel()

	tests := []struct {
		source string
		code   source.Code
	}{
		{`\begin{unknown}x\end{unknown}`, source.CodeInvalidEnvironment},
		{`\begin{matrix}x`, source.CodeInvalidEnvironment},
		{`\begin{matrix}x\end{pmatrix}`, source.CodeInvalidEnvironment},
		{`\begin{array}a\end{array}`, source.CodeMissingArgument},
		{`\begin{alignat*}{0}x&=1\end{alignat*}`, source.CodeInvalidValue},
		{`\begin{alignat*}{-2}x&=1\end{alignat*}`, source.CodeInvalidValue},
	}
	for _, tc := range tests {
		tc := tc
		t.Run(tc.source, func(t *testing.T) {
			t.Parallel()
			result := parseTest(t, tc.source, Options{})
			if !hasDiagnostic(result.Diagnostics, tc.code) {
				t.Fatalf("diagnostics = %v, want %s", diagnosticCodes(result.Diagnostics), tc.code)
			}
		})
	}
}
