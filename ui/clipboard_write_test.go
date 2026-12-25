package ui

import "testing"

type recordClipboard struct{ text string }

func (c *recordClipboard) ReadText() string   { return c.text }
func (c *recordClipboard) WriteText(s string) { c.text = s }

func TestEngineWriteClipboardText(t *testing.T) {
	var nilEng *Engine
	if nilEng.WriteClipboardText("x") {
		t.Fatal("nil Engine WriteClipboardText must return false")
	}
	tr := NewTester(func() { Text("ok") }, 200, 60)
	if tr.Engine().WriteClipboardText("before-install") {
		t.Fatal("engine without clipboard backend must return false")
	}
	mc := &recordClipboard{}
	tr.Engine().SetClipboard(mc)
	if !tr.Engine().WriteClipboardText("deadbeef") || mc.text != "deadbeef" {
		t.Fatalf("WriteClipboardText did not reach clipboard backend: %+v", mc)
	}
}
