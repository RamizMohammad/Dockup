package hub

import (
	"bytes"
	"image"
	"image/png"
	"testing"
)

func TestSniffLogo(t *testing.T) {
	var buf bytes.Buffer
	png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 4, 4)))
	if k, err := sniffLogo(buf.Bytes()); err != nil || k != "image/png" {
		t.Fatalf("png: %q %v", k, err)
	}
	good := []string{
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 8 8"><circle cx="4" cy="4" r="3"/></svg>`,
		"<?xml version=\"1.0\"?>\n<!-- made by hand -->\n<!DOCTYPE svg PUBLIC \"-//W3C//DTD SVG 1.1//EN\" \"x.dtd\">\n<svg><rect width=\"1\" height=\"1\"/></svg>",
	}
	for _, s := range good {
		if k, err := sniffLogo([]byte(s)); err != nil || k != "image/svg+xml" {
			t.Errorf("svg %q: %q %v", s, k, err)
		}
	}
	bad := []string{
		"",
		"hello",
		`<html><svg></svg></html>`,
		`<svg><script>alert(1)</script></svg>`,
		`<svg onload="alert(1)"></svg>`,
		`<svg><a href="javascript:alert(1)"><rect/></a></svg>`,
		`<svg><foreignObject><div/></foreignObject></svg>`,
		`<?xml version="1.0"?><!DOCTYPE svg [<!ENTITY x "y">]><svg>&x;</svg>`,
		`<svg><image href="https://example.com/a.png"/></svg>`,
		"\x89PNG\r\n\x1a\nnot really",
	}
	for _, s := range bad {
		if k, err := sniffLogo([]byte(s)); err == nil {
			t.Errorf("accepted %q as %q", s, k)
		}
	}
}
