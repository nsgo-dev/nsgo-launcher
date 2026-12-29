//go:build !js && !wasm

package launcher

import (
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/gpu"
)

// TestKilnRendererDrawsEveryShading creates the preview's shaders, which NSGo compiles only at run time and whose errors the viewport does not show.
func TestKilnRendererDrawsEveryShading(t *testing.T) {
	useTempKilnCache(t)
	l := New(Options{ConfigPath: filepath.Join(t.TempDir(), "launcher.yaml")})
	defer l.Close()
	sw := gpu.NewSoftwareRenderer(160, 90, kilnViewportDepthFormat)
	defer sw.Close()
	r, err := newKilnGPURenderer(sw.Device())
	if err != nil {
		t.Fatal(err)
	}
	defer r.close()
	for _, id := range []string{"boombox", "lantern-shrine"} {
		if err := l.OpenKilnExample(id); err != nil {
			t.Fatal(err)
		}
		for _, shading := range []string{"lit", "clay", "normal"} {
			l.SetKilnShading(shading)
			r.hasDrawn = false
			f := sw.Device().BeginFrame(time.Now())
			r.renderFrame(f, l.kilnViewportSnap())
			f.Submit()
			sw.WaitIdle()
			if err := sw.LastError(); err != nil {
				t.Fatalf("%s %s: %v", id, shading, err)
			}
			img := sw.Image()
			if !r.hasDrawn || !slices.ContainsFunc(img.Pix[4:], func(p uint8) bool { return p != img.Pix[0] && p != 0xFF }) {
				t.Errorf("%s %s: the renderer drew nothing", id, shading)
			}
		}
	}
}
