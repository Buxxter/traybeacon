package icons

import (
	"bytes"
	"image/png"
	"testing"

	"github.com/buxxter/traybeacon/internal/win32"
)

func TestEmbeddedSet(t *testing.T) {
	t.Parallel()

	set := New()
	if err := set.open(); err != nil {
		t.Fatalf("open: %v", err)
	}
	if len(set.files) < 7000 {
		t.Errorf("icon set has %d entries, want the full MDI set", len(set.files))
	}
	for _, name := range []string{"flash", "robot", "weather-night", "help-circle", "calendar-clock", "cloud-upload"} {
		if _, ok := set.files[name]; !ok {
			t.Errorf("icon %q is missing from the set", name)
		}
	}
}

func TestRenderPNG(t *testing.T) {
	t.Parallel()

	set := New()
	if err := set.open(); err != nil {
		t.Fatalf("open: %v", err)
	}
	svg, ok := set.read("weather-night")
	if !ok {
		t.Fatal("weather-night is missing")
	}

	data, err := RenderPNG(svg, "#2ecc71")
	if err != nil {
		t.Fatalf("RenderPNG: %v", err)
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("png.Decode: %v", err)
	}
	if got := img.Bounds(); got.Dx() != Size || got.Dy() != Size {
		t.Fatalf("image is %dx%d, want %dx%d", got.Dx(), got.Dy(), Size, Size)
	}

	nonTransparent := 0
	for y := 0; y < Size; y++ {
		for x := 0; x < Size; x++ {
			_, _, _, alpha := img.At(x, y).RGBA()
			if alpha != 0 {
				nonTransparent++
			}
		}
	}
	if nonTransparent == 0 {
		t.Error("rendered icon is fully transparent")
	}
}

func TestApplyFill(t *testing.T) {
	t.Parallel()

	src := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24">` +
		`<path fill="none" d="M0 0h24v24H0z"/>` +
		`<path d="M12 2L2 22h20z"/>` +
		`</svg>`

	out := applyFill(src, "#e74c3c")
	if !bytes.Contains([]byte(out), []byte(`fill="#e74c3c"`)) {
		t.Errorf("root fill was not applied: %s", out)
	}
	if !bytes.Contains([]byte(out), []byte(`fill="none"`)) {
		t.Errorf("explicit fill=none was overwritten: %s", out)
	}
}

func TestApplyFillReplacesExistingRootFill(t *testing.T) {
	t.Parallel()

	src := `<svg fill="#000000" viewBox="0 0 24 24"><path d="M0 0h24v24H0z"/></svg>`
	out := applyFill(src, "#3498db")
	if bytes.Count([]byte(out), []byte("fill=")) != 1 {
		t.Errorf("expected exactly one fill attribute, got: %s", out)
	}
	if !bytes.Contains([]byte(out), []byte(`fill="#3498db"`)) {
		t.Errorf("fill was not replaced: %s", out)
	}
}

func TestNormalize(t *testing.T) {
	t.Parallel()

	if got := Normalize("mdi:flash"); got != "flash" {
		t.Errorf("Normalize = %q", got)
	}
	if got := Normalize("flash"); got != "flash" {
		t.Errorf("Normalize = %q", got)
	}
}

func TestCloseDestroysCache(t *testing.T) {
	t.Parallel()

	set := New()
	if _, err := set.HICON("mdi:flash", "#e74c3c"); err != nil {
		t.Fatalf("HICON: %v", err)
	}
	set.Close()
	if len(set.cache) != 0 {
		t.Errorf("cache still has %d entries after Close", len(set.cache))
	}
}

func TestHICONFallbackForUnknownName(t *testing.T) {
	t.Parallel()

	set := New()
	hicon, err := set.HICON("mdi:definitely-not-a-real-icon", "#ff0000")
	if err != nil {
		t.Fatalf("HICON: %v", err)
	}
	if hicon == 0 {
		t.Fatal("HICON returned a zero handle")
	}
	win32.DestroyIcon(hicon)
}
