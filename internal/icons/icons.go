// Package icons turns Material Design Icons names and colors into Windows
// icon handles. The whole icon set is embedded into the executable, so no
// network access is needed at runtime.
package icons

import (
	"archive/zip"
	"bytes"
	"fmt"
	"image"
	"image/png"
	"io"
	"regexp"
	"strings"
	"sync"

	"github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"

	"github.com/buxxter/traybeacon/assets"
	"github.com/buxxter/traybeacon/internal/win32"
)

// Size is the edge length of the rendered icon in pixels.
const Size = 64

// Fallback is shown when the requested icon is not present in the set.
const Fallback = "help-circle"

var nameRE = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

var fillRE = regexp.MustCompile(`\sfill="[^"]*"`)

type key struct {
	name  string
	color string
}

// Set is a loaded icon set with an in-memory HICON cache.
type Set struct {
	once  sync.Once
	files map[string]*zip.File
	err   error

	mu    sync.Mutex
	cache map[key]win32.HICON
}

// New creates an empty set. The embedded archive is opened on first use.
func New() *Set {
	return &Set{cache: make(map[key]win32.HICON)}
}

func (s *Set) open() error {
	s.once.Do(func() {
		archive, err := zip.NewReader(bytes.NewReader(assets.MDI), int64(len(assets.MDI)))
		if err != nil {
			s.err = fmt.Errorf("open embedded icon set: %w", err)
			return
		}
		s.files = make(map[string]*zip.File, len(archive.File))
		for _, file := range archive.File {
			name, ok := strings.CutSuffix(file.Name, ".svg")
			if !ok {
				continue
			}
			s.files[name] = file
		}
	})
	return s.err
}

// Normalize strips the "mdi:" prefix.
func Normalize(name string) string {
	return strings.TrimPrefix(name, "mdi:")
}

// HICON returns an icon handle for the given name and color. Unknown names
// fall back to Fallback; the returned handle is owned by the Set.
func (s *Set) HICON(name, color string) (win32.HICON, error) {
	if err := s.open(); err != nil {
		return 0, err
	}

	normalized := Normalize(name)
	if !nameRE.MatchString(normalized) {
		normalized = Fallback
	}
	svg, ok := s.read(normalized)
	if !ok {
		normalized = Fallback
		svg, ok = s.read(normalized)
		if !ok {
			return 0, fmt.Errorf("embedded icon set has no %q", Fallback)
		}
	}

	cacheKey := key{name: normalized, color: strings.ToLower(color)}
	s.mu.Lock()
	if hicon, ok := s.cache[cacheKey]; ok {
		s.mu.Unlock()
		return hicon, nil
	}
	s.mu.Unlock()

	pngData, err := RenderPNG(svg, color)
	if err != nil {
		return 0, fmt.Errorf("render %q: %w", normalized, err)
	}
	hicon, err := win32.CreateIconFromResource(pngData, Size, Size)
	if err != nil {
		return 0, fmt.Errorf("create icon %q: %w", normalized, err)
	}

	s.mu.Lock()
	s.cache[cacheKey] = hicon
	s.mu.Unlock()
	return hicon, nil
}

// Close destroys all cached icon handles. The set must not be used after
// Close.
func (s *Set) Close() {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for cacheKey, hicon := range s.cache {
		win32.DestroyIcon(hicon)
		delete(s.cache, cacheKey)
	}
}

func (s *Set) read(name string) ([]byte, bool) {
	file, ok := s.files[name]
	if !ok {
		return nil, false
	}
	reader, err := file.Open()
	if err != nil {
		return nil, false
	}
	defer reader.Close()

	data, err := io.ReadAll(reader)
	if err != nil {
		return nil, false
	}
	return data, true
}

// RenderPNG renders an SVG document into a 64x64 PNG with the given fill
// color applied to the root element.
func RenderPNG(svg []byte, color string) ([]byte, error) {
	imageData, err := renderImage(applyFill(string(svg), color))
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, imageData); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func renderImage(svg string) (*image.RGBA, error) {
	icon, err := oksvg.ReadIconStream(strings.NewReader(svg), oksvg.WarnErrorMode)
	if err != nil {
		return nil, err
	}
	img := image.NewRGBA(image.Rect(0, 0, Size, Size))
	scanner := rasterx.NewScannerGV(Size, Size, img, img.Bounds())
	dasher := rasterx.NewDasher(Size, Size, scanner)
	icon.SetTarget(0, 0, Size, Size)
	icon.Draw(dasher, 1.0)
	return img, nil
}

// applyFill sets fill on the root <svg> element, keeping explicit fills on
// paths intact.
func applyFill(svg, color string) string {
	start := strings.Index(svg, "<svg")
	if start < 0 {
		return svg
	}
	end := strings.Index(svg[start:], ">")
	if end < 0 {
		return svg
	}
	end += start
	tag := svg[start:end]
	attribute := fmt.Sprintf(`fill="%s"`, color)
	if fillRE.MatchString(tag) {
		tag = fillRE.ReplaceAllString(tag, " "+attribute)
	} else {
		tag += " " + attribute
	}
	return svg[:start] + tag + svg[end:]
}
