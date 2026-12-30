//go:build darwin && !ios

package macos

import (
	"fmt"
	"math"

	"github.com/amuluze/kite/ui"
)

const (
	stackKindClip uint8 = iota + 1
	stackKindTransform
	stackKindLayer
)

// PaintScene draws a UI display list into a CoreGraphics context whose user
// space is in points. The context belongs to an AppKit view with a bottom-left
// origin; the scene uses a top-left origin, so Y is flipped per primitive and
// node transforms are conjugated into bottom-left CTM space (see cgCTMForUI).
//
// All graphics-state and transparency-layer push/pop pairs in scene.Ops must be
// strictly LIFO balanced. PaintScene tracks every pushed stack entry: unmatched
// or wrongly matched pops never pop outer baseline state, and leftover unmatched
// pushes are unwound before PaintScene panics with an explicit assertion error,
// so a caller's CoreGraphics context is never left with a leaked clip, alpha or
// transform even on malformed input.
func PaintScene(ctx uintptr, viewW, viewH float64, scene ui.Scene) {
	if ctx == 0 {
		return
	}
	load()
	paintOps(ctx, viewW, viewH, scene, nil, ui.Rect{}, false)
}

// paintOps draws scene.Ops (optionally filtered by damage via balanced span
// tables) into ctx with deduplicated graphics-state setters and strict LIFO
// checks. It returns the number of non-skipped ops executed.
func paintOps(ctx uintptr, viewW, viewH float64, scene ui.Scene, spans *sceneSpanTable, damage ui.Rect, useDamage bool) int {
	drawn := 0
	withPool(func() {
		ps := &paintState{}
		ps.save(ctx)
		defer ps.restore(ctx)
		cgSetLineCap(ctx, 1) // round default line cap for OpLine (OpPath scopes its own caps/joins)
		ps.v.lineCap, ps.v.lineCapValid = 1, true

		var stackBuf [32]uint8
		stack := stackBuf[:0]
		mismatched := false

		popEntry := func(kind uint8) {
			if kind == stackKindLayer {
				ps.layerPop(ctx)
			} else {
				ps.restore(ctx)
			}
		}

		for i := 0; i < len(scene.Ops); i++ {
			op := scene.Ops[i]
			if useDamage && spans != nil && spans.skipOK[i] {
				if !paintRectsIntersect(spans.bounds[i], damage) {
					if e := spans.end[i]; e > i {
						i = e // skip whole balanced push..pop block
					}
					continue
				}
			}
			drawn++
			switch op.Kind {
			case ui.OpRect:
				ps.setFill(ctx, op.Color)
				r := toCGRect(op.Rect, viewH)
				if op.Radius > 0 && op.Rect.W > 0 && op.Rect.H > 0 {
					rad := math.Min(op.Radius, math.Min(op.Rect.W, op.Rect.H)/2)
					path := cgPathCreateRounded(r, rad, rad, nil)
					if path != 0 {
						cgAddPath(ctx, path)
						cgFillPath(ctx)
						cgPathRelease(path)
						continue
					}
				}
				cgFillRect(ctx, r)
			case ui.OpStrokeRect:
				if op.Width <= 0 || op.Color.A <= 0 {
					continue
				}
				ps.setStroke(ctx, op.Color)
				ps.setLineWidth(ctx, op.Width)
				r := toCGRect(op.Rect, viewH)
				rad := math.Max(0, math.Min(op.Radius, math.Min(op.Rect.W, op.Rect.H)/2))
				path := cgPathCreateRounded(r, rad, rad, nil)
				if path != 0 {
					cgAddPath(ctx, path)
					cgStrokePath(ctx)
					cgPathRelease(path)
				}
			case ui.OpLine:
				if op.Width <= 0 || op.Color.A <= 0 {
					continue
				}
				ps.setStroke(ctx, op.Color)
				ps.setLineWidth(ctx, op.Width)
				cgMoveToPoint(ctx, op.X, viewH-op.Y)
				cgAddLineToPoint(ctx, op.X2, viewH-op.Y2)
				cgStrokePath(ctx)
			case ui.OpText, ui.OpTextMono:
				if op.Text == "" || op.Color.A <= 0 {
					continue
				}
				line := lineForMode(op.Text, op.FontSize, op.FontWeight, op.Kind == ui.OpTextMono)
				if line == 0 {
					continue
				}
				// Foreground color is applied at draw time, never cached in CTLine.
				// kCGTextFill = 0 fills glyphs with the context fill color.
				ps.setTextMode(ctx, 0)
				ps.setCharSpacing(ctx, op.LetterSpacing)
				ps.setFill(ctx, op.Color)
				cgSetTextPosition(ctx, op.X, viewH-op.Y)
				ctLineDraw(line, ctx)
			case ui.OpClip:
				cgSaveGState(ctx)
				cgClipToRect(ctx, toCGRect(op.Rect, viewH))
				stack = append(stack, stackKindClip)
			case ui.OpUnclip:
				if len(stack) == 0 || stack[len(stack)-1] != stackKindClip {
					mismatched = true
					continue
				}
				stack = stack[:len(stack)-1]
				ps.restore(ctx)
			case ui.OpPath:
				drawPathOp(ps, ctx, viewH, op, scene)
			case ui.OpImage:
				drawImageOp(ctx, viewH, op, scene)
			case ui.OpShadow:
				drawShadowOp(ps, ctx, viewH, op, scene)
			case ui.OpLinearGradient:
				drawLinearGradientOp(ps, ctx, viewH, op, scene)
			case ui.OpPushLayer:
				alpha := op.Value
				if math.IsNaN(alpha) || alpha < 0 {
					alpha = 0
				} else if alpha > 1 {
					alpha = 1
				}
				// Alpha set before BeginTransparencyLayer composites the whole
				// layer group at that alpha; extra Save/Restore isolates alpha and
				// GState cleanly. Pop order is EndTransparencyLayer then Restore.
				cgSaveGState(ctx)
				cgSetAlpha(ctx, alpha)
				cgBeginTransparencyLayer(ctx, 0)
				stack = append(stack, stackKindLayer)
			case ui.OpPopLayer:
				if len(stack) == 0 || stack[len(stack)-1] != stackKindLayer {
					mismatched = true
					continue
				}
				stack = stack[:len(stack)-1]
				popEntry(stackKindLayer)
			case ui.OpPushTransform:
				if op.Ref < 0 || op.Ref >= len(scene.Transforms) {
					continue
				}
				cgSaveGState(ctx)
				m := scene.Transforms[op.Ref]
				if _, ok := m.Inverse(); ok {
					cgConcatCTM(ctx, cgCTMForUI(m, viewH))
				}
				stack = append(stack, stackKindTransform)
			case ui.OpPopTransform:
				if len(stack) == 0 || stack[len(stack)-1] != stackKindTransform {
					mismatched = true
					continue
				}
				stack = stack[:len(stack)-1]
				popEntry(stackKindTransform)
			}
		}

		if mismatched || len(stack) > 0 {
			// Restore the context to its clean baseline state before panicking so
			// recovered callers never inherit a leaked clip, transform or layer.
			for len(stack) > 0 {
				top := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				popEntry(top)
			}
			panic(fmt.Sprintf("kite/macos: PaintScene unbalanced state stack (mismatched pop: %v, unclosed pushes: %d)", mismatched, len(stack)))
		}
	})
	return drawn
}

func toCGRect(r ui.Rect, viewH float64) NSRect {
	return NSRect{
		Origin: NSPoint{X: r.X, Y: viewH - r.Y - r.H},
		Size:   NSSize{Width: r.W, Height: r.H},
	}
}
