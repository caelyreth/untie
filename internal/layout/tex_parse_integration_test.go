//go:build layout_tex_integration

package layout

import (
	"testing"

	"github.com/caelyreth/untie/internal/tex"
	"github.com/caelyreth/untie/ir"
	"github.com/caelyreth/untie/source"
)

// This tagged test crosses the public TeX parser boundary without weakening
// the default architecture allowlist. CI can run it in a dedicated job:
//
//	go test -tags=layout_tex_integration ./internal/layout
func TestPublicTeXParseIRLayout(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		source string
		want   ir.NodeKind
	}{
		{"matrix", `\begin{matrix}a&b\\c&d\end{matrix}`, ir.KindTable},
		{"cases", `\begin{cases}x&x>0\\-x&x<0\end{cases}`, ir.KindFenced},
		{"aligned", `\begin{aligned}x&=1\\y&=2\end{aligned}`, ir.KindMultiline},
		{"inline-math-in-text", `\text{graph: \(y=mx+b\)}`, ir.KindStyle},
		{"operator-limits", `\sum_{i=1}^n i`, ir.KindScripts},
		{"structural-brace", `\overbrace{x+1}^{n}`, ir.KindScripts},
		{"empty-genfrac-style", `\genfrac{}{}{}{}{a}{b}`, ir.KindFraction},
		{"chemistry-group", `\ce{(NH4)2S}`, ir.KindScripts},
		{"chemistry-isotope", `\ce{^{227}_{90}Th+}`, ir.KindScripts},
		{"chemistry-arrow", `\ce{A ->[heat][cat] B}`, ir.KindScripts},
		{"chemistry-quantity", `\pu{123 kJ//mol}`, ir.KindRow},
	}
	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			parsed := tex.Parse(test.source, ir.Display, tex.Options{})
			if len(parsed.Diagnostics) != 0 {
				t.Fatalf("parse diagnostics = %v", parsed.Diagnostics)
			}
			found := false
			if err := ir.WalkWithLimits(parsed.Root, source.Limits{}, func(node ir.Node) bool {
				if node.Kind() == test.want {
					found = true
				}
				return true
			}); err != nil {
				t.Fatal(err)
			}
			if !found {
				t.Fatalf("root = %T, want a node with kind %v", parsed.Root, test.want)
			}
			renderer, _, _ := newTestRenderer(t)
			style := testStyle(16)
			style.GlyphRefs = true
			box, err := renderer.Layout(parsed.Root, ir.Display, style)
			if err != nil {
				t.Fatal(err)
			}
			if err := box.Validate(); err != nil {
				t.Fatal(err)
			}
			if len(box.Items) == 0 || box.Width <= 0 || box.Ascent <= 0 {
				t.Fatalf("box = %+v", box)
			}
		})
	}
}

func TestTeXMultiPairAlignedEnvironmentsLayoutSideBySide(t *testing.T) {
	t.Parallel()

	renderer, _, _ := newTestRenderer(t)
	style := testStyle(16)
	style.GlyphRefs = true

	layoutTeX := func(src string) (float32, []float32) {
		t.Helper()
		parsed := tex.Parse(src, ir.Display, tex.Options{})
		if len(parsed.Diagnostics) != 0 {
			t.Fatalf("%s diagnostics = %v", src, parsed.Diagnostics)
		}
		box, err := renderer.Layout(parsed.Root, ir.Display, style)
		if err != nil {
			t.Fatalf("%s layout error = %v", src, err)
		}
		if err := box.Validate(); err != nil {
			t.Fatalf("%s invalid box: %v", src, err)
		}
		refs := glyphItems(box)
		xs := make([]float32, len(refs))
		for i, ref := range refs {
			xs[i] = ref.At.X
		}
		return box.Width, xs
	}

	alignatWidth, alignatX := layoutTeX(`\begin{alignat*}{2}x&=1&y&=2\\x+z&=3&y'&=4\end{alignat*}`)
	if len(alignatX) != 15 {
		t.Fatalf("alignat* glyph count = %d, want 15", len(alignatX))
	}
	// Row 0: x, =, 1 | y, =, 2 (indices 0..5)
	// Second pair must start strictly after first pair ends, with no overlap.
	if alignatX[3] < alignatX[2]+8-0.01 {
		t.Fatalf("alignat* second pair overlaps first pair: xs=%v", alignatX)
	}
	// Alignment points match across rows: row0 '=' (1) == row1 '=' (9), row0 '=' (4) == row1 '=' (13).
	if !closeHost(alignatX[1], alignatX[9]) || !closeHost(alignatX[4], alignatX[13]) {
		t.Fatalf("alignat* relation columns misaligned: xs=%v", alignatX)
	}

	alignWidth, alignX := layoutTeX(`\begin{align*}a&=b&c&=d\\e&=f&g&=h\end{align*}`)
	if len(alignX) != 12 {
		t.Fatalf("align* glyph count = %d, want 12", len(alignX))
	}
	// Row 0: a(0), =(1), b(2), c(3), =(4), d(5). PairGap = 1em = 16 DIP.
	if gap := alignX[3] - (alignX[2] + 8); !closeHost(gap, 16) {
		t.Fatalf("align* inter-pair gap = %v, want 16; xs=%v", gap, alignX)
	}

	alignedWidth, alignedX := layoutTeX(`\begin{aligned}a&=b&c&=d\\e&=f&g&=h\end{aligned}`)
	if !closeHost(alignedWidth, alignWidth) || len(alignedX) != len(alignX) {
		t.Fatalf("aligned width/count = %v/%d, want %v/%d", alignedWidth, len(alignedX), alignWidth, len(alignX))
	}

	alignatSameWidth, _ := layoutTeX(`\begin{alignat*}{2}a&=b&c&=d\\e&=f&g&=h\end{alignat*}`)
	if !closeHost(alignWidth-alignatSameWidth, 16) {
		t.Fatalf("align* width (%v) - alignat* width (%v) = %v, want 16 (1em pair gap)", alignWidth, alignatSameWidth, alignWidth-alignatSameWidth)
	}
	if alignatWidth <= alignatSameWidth {
		t.Fatalf("wider alignat* width = %v, want > %v", alignatWidth, alignatSameWidth)
	}
}
