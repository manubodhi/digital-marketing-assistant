package ai

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	_ "image/jpeg"
	"image/png"
	"strconv"
	"strings"

	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
	_ "golang.org/x/image/webp"
)

type CompositeInput struct {
	AspectRatio string
	Headline    string
	BadgeText   string
	CTAText     string
	BrandName   string
	Background  []byte
	LogoBytes   []byte
	Brand       BrandContext
}

var (
	parsedBoldFont    *opentype.Font
	parsedRegularFont *opentype.Font
)

func init() {
	parsedBoldFont, _ = opentype.Parse(gobold.TTF)
	parsedRegularFont, _ = opentype.Parse(goregular.TTF)
}

func CompositePoster(input CompositeInput) ([]byte, error) {
	w, h, err := DimensionsForAspectRatio(input.AspectRatio)
	if err != nil {
		return nil, err
	}

	cPrimary := ParseHexColorOrDefault(input.Brand.PrimaryColor, color.RGBA{99, 102, 241, 255})
	cSecondary := ParseHexColorOrDefault(input.Brand.SecondaryColor, color.RGBA{15, 23, 42, 255})
	cAccent := ParseHexColorOrDefault(input.Brand.AccentColor, color.RGBA{245, 158, 11, 255})

	canvas := image.NewRGBA(image.Rect(0, 0, w, h))

	// 1. Background image (cover-cropped) or solid gradient fallback
	if len(input.Background) > 0 {
		if bgImg, _, err := image.Decode(bytes.NewReader(input.Background)); err == nil {
			drawCoverCrop(canvas, bgImg)
		} else {
			fillBrandGradient(canvas, cSecondary, cPrimary)
		}
	} else {
		fillBrandGradient(canvas, cSecondary, cPrimary)
	}

	// 2. Subtle top vignette and bottom gradient scrim for legible white text
	drawScrim(canvas, cSecondary)

	// 3. Decorative top accent border bar
	drawRoundedRect(canvas, image.Rect(0, 0, w, 12), 0, cAccent)

	margin := int(float64(w) * 0.065)
	if w > h {
		margin = int(float64(h) * 0.08)
	}

	// 4. Corner-pinned Brand Logo top-right inside a rounded light pad
	if len(input.LogoBytes) > 0 {
		if logoImg, _, err := image.Decode(bytes.NewReader(input.LogoBytes)); err == nil {
			maxLogoSide := int(float64(minInt(w, h)) * 0.14)
			if maxLogoSide < 96 {
				maxLogoSide = 96
			}
			pad := 16
			boxSize := maxLogoSide + pad*2
			boxRect := image.Rect(w-margin-boxSize, margin, w-margin, margin+boxSize)
			drawRoundedRect(canvas, boxRect, 20, color.RGBA{255, 255, 255, 238})

			scaledRect := fitRectWithin(logoImg.Bounds().Size(), image.Rect(
				boxRect.Min.X+pad,
				boxRect.Min.Y+pad,
				boxRect.Max.X-pad,
				boxRect.Max.Y-pad,
			))
			xdraw.BiLinear.Scale(canvas, scaledRect, logoImg, logoImg.Bounds(), draw.Over, nil)
		}
	}

	// 5. Accent offer / preset badge top-left
	badgeLabel := strings.ToUpper(strings.TrimSpace(input.BadgeText))
	if badgeLabel == "" {
		badgeLabel = strings.ToUpper(strings.TrimSpace(input.BrandName))
	}
	if badgeLabel == "" {
		badgeLabel = "FEATURED CAMPAIGN"
	}

	regularSize := float64(minInt(w, h)) * 0.028
	if regularSize < 24 {
		regularSize = 24
	}
	headlineSize := float64(minInt(w, h)) * 0.062
	if w > h {
		headlineSize = float64(h) * 0.068
	}

	badgeFace := newFontFace(parsedBoldFont, regularSize*0.85)
	if badgeFace != nil {
		defer func() { _ = badgeFace.Close() }()
		tw := font.MeasureString(badgeFace, badgeLabel).Ceil()
		badgeRect := image.Rect(margin, margin, margin+tw+44, margin+54)
		if badgeRect.Max.X > w-margin*3 {
			badgeRect.Max.X = w - margin*3
		}
		drawRoundedRect(canvas, badgeRect, 27, cAccent)
		textCol := contrastTextColor(cAccent)
		drawTextLine(canvas, badgeFace, badgeLabel, badgeRect.Min.X+22, badgeRect.Min.Y+36, textCol)
	}

	// 6. CTA pill near bottom-left
	ctaLabel := strings.TrimSpace(input.CTAText)
	if ctaLabel == "" {
		ctaLabel = "Explore Offer"
	}
	ctaHeight := 68
	ctaBottom := h - margin
	ctaY := ctaBottom - ctaHeight
	ctaFace := newFontFace(parsedBoldFont, regularSize*1.05)
	if ctaFace != nil {
		defer func() { _ = ctaFace.Close() }()
		ctaWidth := font.MeasureString(ctaFace, ctaLabel).Ceil() + 64
		if ctaWidth > w-2*margin {
			ctaWidth = w - 2*margin
		}
		ctaRect := image.Rect(margin, ctaY, margin+ctaWidth, ctaBottom)
		drawRoundedRect(canvas, ctaRect, 16, cPrimary)
		drawTextLine(canvas, ctaFace, ctaLabel, ctaRect.Min.X+32, ctaRect.Min.Y+45, contrastTextColor(cPrimary))
	}

	// 7. Brand subtitle & word-wrapped Headline right above CTA
	brandTag := strings.TrimSpace(input.BrandName)
	headlineFace := newFontFace(parsedBoldFont, headlineSize)
	subFace := newFontFace(parsedRegularFont, regularSize)

	maxTextWidth := w - 2*margin
	headlineText := strings.TrimSpace(input.Headline)
	if headlineText == "" {
		headlineText = "Create campaigns that stand out"
	}

	var headlineLines []string
	if headlineFace != nil {
		defer func() { _ = headlineFace.Close() }()
		headlineLines = wrapText(headlineFace, headlineText, maxTextWidth, 3)
	}

	lineHeight := int(headlineSize * 1.2)
	brandTagGap := 0
	if brandTag != "" && subFace != nil {
		brandTagGap = int(regularSize * 1.8)
	}

	blockHeight := len(headlineLines)*lineHeight + brandTagGap
	textStartY := ctaY - 34 - blockHeight
	if textStartY < margin+120 {
		textStartY = margin + 120
	}

	if brandTag != "" && subFace != nil {
		defer func() { _ = subFace.Close() }()
		drawTextLine(canvas, subFace, brandTag, margin, textStartY+int(regularSize), color.RGBA{226, 232, 240, 255})
		textStartY += brandTagGap
	}

	if headlineFace != nil {
		for i, line := range headlineLines {
			y := textStartY + (i+1)*int(headlineSize*1.05) + i*int(headlineSize*0.15)
			drawTextLine(canvas, headlineFace, line, margin, y, color.RGBA{255, 255, 255, 255})
		}
	}

	var out bytes.Buffer
	if err := png.Encode(&out, canvas); err != nil {
		return nil, fmt.Errorf("encode composited poster PNG: %w", err)
	}
	return out.Bytes(), nil
}

func newFontFace(f *opentype.Font, sizePt float64) font.Face {
	if f == nil {
		return nil
	}
	face, err := opentype.NewFace(f, &opentype.FaceOptions{
		Size:    sizePt,
		DPI:     72,
		Hinting: font.HintingFull,
	})
	if err != nil {
		return nil
	}
	return face
}

func wrapText(face font.Face, text string, maxWidth int, maxLines int) []string {
	words := strings.Fields(text)
	if len(words) == 0 {
		return nil
	}
	var lines []string
	current := ""
	for i, word := range words {
		candidate := word
		if current != "" {
			candidate = current + " " + word
		}
		if font.MeasureString(face, candidate).Ceil() <= maxWidth {
			current = candidate
			continue
		}
		if current != "" {
			lines = append(lines, current)
		}
		if maxLines > 0 && len(lines) >= maxLines {
			last := lines[len(lines)-1]
			lines[len(lines)-1] = truncateWithEllipsis(face, last, maxWidth)
			return lines
		}
		current = word
		if maxLines > 0 && len(lines) == maxLines-1 && i < len(words)-1 {
			remaining := strings.Join(words[i:], " ")
			lines = append(lines, truncateWithEllipsis(face, remaining, maxWidth))
			return lines
		}
	}
	if current != "" {
		if maxLines > 0 && len(lines) >= maxLines {
			lines[maxLines-1] = truncateWithEllipsis(face, lines[maxLines-1], maxWidth)
		} else {
			lines = append(lines, truncateWithEllipsis(face, current, maxWidth))
		}
	}
	return lines
}

func truncateWithEllipsis(face font.Face, text string, maxWidth int) string {
	if font.MeasureString(face, text).Ceil() <= maxWidth {
		return text
	}
	runes := []rune(text)
	for len(runes) > 3 {
		runes = runes[:len(runes)-1]
		cand := string(runes) + "..."
		if font.MeasureString(face, cand).Ceil() <= maxWidth {
			return cand
		}
	}
	return text
}

func drawTextLine(dst draw.Image, face font.Face, text string, x, y int, col color.Color) {
	d := &font.Drawer{
		Dst:  dst,
		Src:  image.NewUniform(col),
		Face: face,
		Dot:  fixed.P(x, y),
	}
	d.DrawString(text)
}

func drawCoverCrop(dst *image.RGBA, src image.Image) {
	dstBounds := dst.Bounds()
	srcBounds := src.Bounds()
	dstRatio := float64(dstBounds.Dx()) / float64(dstBounds.Dy())
	srcRatio := float64(srcBounds.Dx()) / float64(srcBounds.Dy())

	crop := srcBounds
	if srcRatio > dstRatio {
		targetW := int(float64(srcBounds.Dy()) * dstRatio)
		offsetX := (srcBounds.Dx() - targetW) / 2
		crop = image.Rect(srcBounds.Min.X+offsetX, srcBounds.Min.Y, srcBounds.Min.X+offsetX+targetW, srcBounds.Max.Y)
	} else if srcRatio < dstRatio {
		targetH := int(float64(srcBounds.Dx()) / dstRatio)
		offsetY := (srcBounds.Dy() - targetH) / 2
		crop = image.Rect(srcBounds.Min.X, srcBounds.Min.Y+offsetY, srcBounds.Max.X, srcBounds.Min.Y+offsetY+targetH)
	}
	xdraw.BiLinear.Scale(dst, dstBounds, src, crop, draw.Src, nil)
}

func fillBrandGradient(dst *image.RGBA, c1, c2 color.RGBA) {
	b := dst.Bounds()
	w, h := b.Dx(), b.Dy()
	for y := 0; y < h; y++ {
		ty := float64(y) / float64(h)
		for x := 0; x < w; x++ {
			tx := float64(x) / float64(w)
			dst.SetRGBA(x, y, blendColor(c1, c2, 0.5*tx+0.5*ty))
		}
	}
}

func drawScrim(dst *image.RGBA, baseTint color.RGBA) {
	b := dst.Bounds()
	w, h := b.Dx(), b.Dy()
	startY := int(float64(h) * 0.42)
	for y := startY; y < h; y++ {
		progress := float64(y-startY) / float64(h-startY)
		alpha := progress * 0.80
		for x := 0; x < w; x++ {
			cur := dst.RGBAAt(x, y)
			dark := color.RGBA{
				R: uint8(float64(baseTint.R) * 0.25),
				G: uint8(float64(baseTint.G) * 0.25),
				B: uint8(float64(baseTint.B) * 0.30),
				A: 255,
			}
			dst.SetRGBA(x, y, blendColor(cur, dark, alpha))
		}
	}
}

func drawRoundedRect(dst *image.RGBA, rect image.Rectangle, radius int, col color.RGBA) {
	rect = rect.Intersect(dst.Bounds())
	if rect.Empty() {
		return
	}
	for y := rect.Min.Y; y < rect.Max.Y; y++ {
		for x := rect.Min.X; x < rect.Max.X; x++ {
			if radius > 0 && !insideRoundedRect(x, y, rect, radius) {
				continue
			}
			if col.A == 255 {
				dst.SetRGBA(x, y, col)
			} else {
				a := float64(col.A) / 255.0
				cur := dst.RGBAAt(x, y)
				dst.SetRGBA(x, y, blendColor(cur, col, a))
			}
		}
	}
}

func insideRoundedRect(x, y int, r image.Rectangle, rad int) bool {
	if rad <= 0 {
		return true
	}
	inLeft := x < r.Min.X+rad
	inRight := x >= r.Max.X-rad
	inTop := y < r.Min.Y+rad
	inBottom := y >= r.Max.Y-rad

	var cx, cy int
	switch {
	case inLeft && inTop:
		cx, cy = r.Min.X+rad, r.Min.Y+rad
	case inRight && inTop:
		cx, cy = r.Max.X-rad-1, r.Min.Y+rad
	case inLeft && inBottom:
		cx, cy = r.Min.X+rad, r.Max.Y-rad-1
	case inRight && inBottom:
		cx, cy = r.Max.X-rad-1, r.Max.Y-rad-1
	default:
		return true
	}
	dx := x - cx
	dy := y - cy
	return dx*dx+dy*dy <= rad*rad
}

func fitRectWithin(src image.Point, bounds image.Rectangle) image.Rectangle {
	if src.X <= 0 || src.Y <= 0 {
		return bounds
	}
	bw, bh := bounds.Dx(), bounds.Dy()
	scaleX := float64(bw) / float64(src.X)
	scaleY := float64(bh) / float64(src.Y)
	scale := scaleX
	if scaleY < scale {
		scale = scaleY
	}
	w := int(float64(src.X) * scale)
	h := int(float64(src.Y) * scale)
	x0 := bounds.Min.X + (bw-w)/2
	y0 := bounds.Min.Y + (bh-h)/2
	return image.Rect(x0, y0, x0+w, y0+h)
}

func ParseHexColorOrDefault(hex string, fallback color.RGBA) color.RGBA {
	s := strings.TrimPrefix(strings.TrimSpace(hex), "#")
	if len(s) != 6 {
		return fallback
	}
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return fallback
	}
	return color.RGBA{
		R: uint8((v >> 16) & 0xff),
		G: uint8((v >> 8) & 0xff),
		B: uint8(v & 0xff),
		A: 255,
	}
}

func blendColor(a, b color.RGBA, t float64) color.RGBA {
	if t <= 0 {
		return a
	}
	if t >= 1 {
		return b
	}
	return color.RGBA{
		R: uint8(float64(a.R)*(1-t) + float64(b.R)*t),
		G: uint8(float64(a.G)*(1-t) + float64(b.G)*t),
		B: uint8(float64(a.B)*(1-t) + float64(b.B)*t),
		A: 255,
	}
}

func contrastTextColor(bg color.RGBA) color.RGBA {
	luma := 0.299*float64(bg.R) + 0.587*float64(bg.G) + 0.114*float64(bg.B)
	if luma > 160 {
		return color.RGBA{15, 23, 42, 255}
	}
	return color.RGBA{255, 255, 255, 255}
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
