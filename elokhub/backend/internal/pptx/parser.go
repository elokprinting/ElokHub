package pptx

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

type ParsedSlide struct {
	SlideNumber int
	Badge       string
	Title       string
	Subtitle    string
	Bullets     []string
	Notes       string
	ImageURL    string
	LayoutHint  string // "HERO" | "CONTENT" | "SPLIT_IMAGE" | "FULL_IMAGE"
}

type DeckTheme struct {
	ThemeBgURL  string
	ThemeAccent string
}

type relEntry struct {
	ID     string `xml:"Id,attr"`
	Type   string `xml:"Type,attr"`
	Target string `xml:"Target,attr"`
}

type relsDoc struct {
	Rels []relEntry `xml:"Relationship"`
}

type textBlock struct {
	Name      string
	PHType    string
	X         int64
	Y         int64
	MaxFontPt int
	Lines     []string
}

type picInfo struct {
	Name  string
	RelID string
	CX    int64
	CY    int64
}

var slideNumRe = regexp.MustCompile(`(\d+)\.xml$`)

// ParsePPTX extracts ordered slides, structured text, speaker notes, and foreground images from a .pptx stream.
func ParsePPTX(r io.ReaderAt, size int64, mediaOutDir, urlPrefix string) ([]ParsedSlide, error) {
	slides, _, err := ParsePPTXWithTheme(r, size, mediaOutDir, urlPrefix)
	return slides, err
}

// ParsePPTXWithTheme extracts slides along with deck background theme assets/accent colors.
func ParsePPTXWithTheme(r io.ReaderAt, size int64, mediaOutDir, urlPrefix string) ([]ParsedSlide, DeckTheme, error) {
	var theme DeckTheme
	zr, err := zip.NewReader(r, size)
	if err != nil {
		return nil, theme, fmt.Errorf("file bukan arsip PPTX valid: %w", err)
	}

	entryMap := make(map[string]*zip.File, len(zr.File))
	for _, f := range zr.File {
		entryMap[strings.TrimPrefix(path.Clean(strings.ReplaceAll(f.Name, "\\", "/")), "/")] = f
	}

	slidePaths := resolveSlideOrder(entryMap)
	if len(slidePaths) == 0 {
		return nil, theme, fmt.Errorf("tidak ditemukan slide di dalam file PPTX")
	}

	slides := make([]ParsedSlide, 0, len(slidePaths))
	for idx, spPath := range slidePaths {
		zf := entryMap[spPath]
		if zf == nil {
			continue
		}
		rawXML, err := readZipEntry(zf)
		if err != nil {
			return nil, theme, fmt.Errorf("gagal membaca slide %d: %w", idx+1, err)
		}

		blocks, pics := extractSlideContent(rawXML)
		rels := readSlideRels(entryMap, spPath)
		if idx == 0 {
			theme = extractDeckThemeAssets(rawXML, entryMap, pics, rels, spPath, mediaOutDir, urlPrefix)
		}
		notes := extractNotes(entryMap, spPath, rels)
		imgURL := extractForegroundImage(entryMap, pics, rels, spPath, mediaOutDir, urlPrefix, idx+1)

		ps := classifySlide(idx+1, blocks, notes, imgURL)
		slides = append(slides, ps)
	}

	return slides, theme, nil
}

func resolveSlideOrder(entryMap map[string]*zip.File) []string {
	presFile := entryMap["ppt/presentation.xml"]
	relsFile := entryMap["ppt/_rels/presentation.xml.rels"]
	if presFile != nil && relsFile != nil {
		presBytes, err1 := readZipEntry(presFile)
		relsBytes, err2 := readZipEntry(relsFile)
		if err1 == nil && err2 == nil {
			var rd relsDoc
			if err := xml.Unmarshal(relsBytes, &rd); err == nil {
				idToTarget := make(map[string]string, len(rd.Rels))
				for _, rel := range rd.Rels {
					idToTarget[rel.ID] = rel.Target
				}
				rids := parsePresentationSlideRIDs(presBytes)
				ordered := make([]string, 0, len(rids))
				for _, rid := range rids {
					if target, ok := idToTarget[rid]; ok {
						resolved := resolveZipRelPath("ppt/presentation.xml", target)
						if entryMap[resolved] != nil {
							ordered = append(ordered, resolved)
						}
					}
				}
				if len(ordered) > 0 {
					return ordered
				}
			}
		}
	}

	// Fallback: sorted ppt/slides/slideN.xml
	var paths []string
	for p := range entryMap {
		if strings.HasPrefix(p, "ppt/slides/slide") && strings.HasSuffix(p, ".xml") {
			paths = append(paths, p)
		}
	}
	sort.Slice(paths, func(i, j int) bool {
		return extractTrailingInt(paths[i]) < extractTrailingInt(paths[j])
	})
	return paths
}

func extractTrailingInt(p string) int {
	m := slideNumRe.FindStringSubmatch(p)
	if len(m) == 2 {
		v, _ := strconv.Atoi(m[1])
		return v
	}
	return 0
}

func parsePresentationSlideRIDs(raw []byte) []string {
	dec := xml.NewDecoder(bytes.NewReader(raw))
	var rids []string
	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		if se, ok := tok.(xml.StartElement); ok && se.Name.Local == "sldId" {
			for _, attr := range se.Attr {
				if attr.Name.Local == "id" && attr.Name.Space != "" {
					rids = append(rids, attr.Value)
				}
			}
		}
	}
	return rids
}

func readZipEntry(f *zip.File) ([]byte, error) {
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	// Limit single XML/media entry to 25 MB to prevent zip bombs
	return io.ReadAll(io.LimitReader(rc, 25*1024*1024))
}

func resolveZipRelPath(sourcePath, target string) string {
	t := strings.ReplaceAll(target, "\\", "/")
	if strings.HasPrefix(t, "/") {
		return strings.TrimPrefix(path.Clean(t), "/")
	}
	baseDir := path.Dir(sourcePath)
	return strings.TrimPrefix(path.Clean(path.Join(baseDir, t)), "/")
}

func readSlideRels(entryMap map[string]*zip.File, slidePath string) map[string]relEntry {
	out := make(map[string]relEntry)
	relPath := path.Join(path.Dir(slidePath), "_rels", path.Base(slidePath)+".rels")
	zf := entryMap[relPath]
	if zf == nil {
		return out
	}
	b, err := readZipEntry(zf)
	if err != nil {
		return out
	}
	var rd relsDoc
	if err := xml.Unmarshal(b, &rd); err != nil {
		return out
	}
	for _, r := range rd.Rels {
		out[r.ID] = r
	}
	return out
}

func extractSlideContent(raw []byte) ([]textBlock, []picInfo) {
	dec := xml.NewDecoder(bytes.NewReader(raw))
	var blocks []textBlock
	var pics []picInfo

	var inSP, inPic, inTbl bool
	var curBlock textBlock
	var curPic picInfo
	var inPara, inTableRow bool
	var paraBuf strings.Builder
	var rowCells []string
	var inTextTag bool

	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		switch el := tok.(type) {
		case xml.StartElement:
			local := el.Name.Local
			switch local {
			case "sp":
				if !inSP && !inPic {
					inSP = true
					curBlock = textBlock{}
				}
			case "pic":
				if !inPic {
					inPic = true
					curPic = picInfo{}
				}
			case "cNvPr":
				for _, a := range el.Attr {
					if a.Name.Local == "name" {
						if inSP {
							curBlock.Name = a.Value
						}
						if inPic {
							curPic.Name = a.Value
						}
					}
				}
			case "ph":
				if inSP {
					for _, a := range el.Attr {
						if a.Name.Local == "type" {
							curBlock.PHType = strings.ToLower(a.Value)
						}
					}
				}
			case "off":
				if inSP {
					for _, a := range el.Attr {
						if a.Name.Local == "x" {
							curBlock.X, _ = strconv.ParseInt(a.Value, 10, 64)
						} else if a.Name.Local == "y" {
							curBlock.Y, _ = strconv.ParseInt(a.Value, 10, 64)
						}
					}
				}
			case "ext":
				if inPic {
					for _, a := range el.Attr {
						if a.Name.Local == "cx" {
							curPic.CX, _ = strconv.ParseInt(a.Value, 10, 64)
						} else if a.Name.Local == "cy" {
							curPic.CY, _ = strconv.ParseInt(a.Value, 10, 64)
						}
					}
				}
			case "blip":
				if inPic && curPic.RelID == "" {
					for _, a := range el.Attr {
						if a.Name.Local == "embed" {
							curPic.RelID = a.Value
						}
					}
				}
			case "tbl":
				if !inTbl {
					inTbl = true
					curBlock = textBlock{}
				}
			case "tr":
				if inTbl {
					inTableRow = true
					rowCells = nil
				}
			case "p":
				if inSP || inTbl {
					inPara = true
					paraBuf.Reset()
				}
			case "rPr", "defRPr":
				if inSP || inTbl {
					for _, a := range el.Attr {
						if a.Name.Local == "sz" {
							if sz, err := strconv.Atoi(a.Value); err == nil {
								pt := sz / 100
								if pt > curBlock.MaxFontPt {
									curBlock.MaxFontPt = pt
								}
							}
						}
					}
				}
			case "t":
				if inPara {
					inTextTag = true
				}
			case "br":
				if inPara {
					paraBuf.WriteByte(' ')
				}
			}

		case xml.CharData:
			if inTextTag {
				paraBuf.Write(el)
			}

		case xml.EndElement:
			local := el.Name.Local
			switch local {
			case "t":
				inTextTag = false
			case "p":
				if inPara {
					line := collapseSpaces(paraBuf.String())
					if line != "" {
						if inTableRow {
							rowCells = append(rowCells, line)
						} else if inSP {
							curBlock.Lines = append(curBlock.Lines, line)
						}
					}
					inPara = false
					paraBuf.Reset()
				}
			case "tr":
				if inTbl && inTableRow {
					if len(rowCells) > 0 {
						curBlock.Lines = append(curBlock.Lines, strings.Join(rowCells, " · "))
					}
					inTableRow = false
				}
			case "tbl":
				if inTbl {
					if len(curBlock.Lines) > 0 {
						blocks = append(blocks, curBlock)
					}
					inTbl = false
				}
			case "sp":
				if inSP {
					if len(curBlock.Lines) > 0 {
						blocks = append(blocks, curBlock)
					}
					inSP = false
				}
			case "pic":
				if inPic {
					if curPic.RelID != "" {
						pics = append(pics, curPic)
					}
					inPic = false
				}
			}
		}
	}

	return blocks, pics
}

func extractNotes(entryMap map[string]*zip.File, slidePath string, rels map[string]relEntry) string {
	for _, rel := range rels {
		if strings.Contains(strings.ToLower(rel.Type), "notesslide") {
			notePath := resolveZipRelPath(slidePath, rel.Target)
			zf := entryMap[notePath]
			if zf == nil {
				continue
			}
			raw, err := readZipEntry(zf)
			if err != nil {
				continue
			}
			blocks, _ := extractSlideContent(raw)
			var parts []string
			for _, b := range blocks {
				if b.PHType == "sldnum" || b.PHType == "sldimg" {
					continue
				}
				for _, l := range b.Lines {
					parts = append(parts, l)
				}
			}
			return strings.Join(parts, "\n")
		}
	}
	return ""
}

func extractDeckThemeAssets(rawXML []byte, entryMap map[string]*zip.File, pics []picInfo, rels map[string]relEntry, slidePath, mediaOutDir, urlPrefix string) DeckTheme {
	var theme DeckTheme
	// Extract first non-white/non-dark srgbClr accent hex
	srgbRe := regexp.MustCompile(`<a:srgbClr\s+val="([0-9A-Fa-f]{6})"`)
	for _, m := range srgbRe.FindAllSubmatch(rawXML, -1) {
		hex := strings.ToUpper(string(m[1]))
		if hex != "FFFFFF" && hex != "000000" && hex != "04051A" && hex != "040618" {
			theme.ThemeAccent = "#" + hex
			break
		}
	}
	if mediaOutDir == "" || urlPrefix == "" {
		return theme
	}
	for _, pic := range pics {
		nameLower := strings.ToLower(pic.Name)
		if nameLower == "!!stage_bg" || (pic.CX >= 11000000 && pic.CY >= 6000000) {
			rel, ok := rels[pic.RelID]
			if !ok {
				continue
			}
			zf := entryMap[resolveZipRelPath(slidePath, rel.Target)]
			if zf == nil {
				continue
			}
			data, err := readZipEntry(zf)
			if err != nil || len(data) == 0 {
				continue
			}
			mimeType := http.DetectContentType(data)
			var ext string
			switch mimeType {
			case "image/png":
				ext = ".png"
			case "image/jpeg":
				ext = ".jpg"
			case "image/webp":
				ext = ".webp"
			default:
				continue
			}
			if err := os.MkdirAll(mediaOutDir, 0755); err == nil {
				fn := "theme_bg" + ext
				if os.WriteFile(filepath.Join(mediaOutDir, fn), data, 0644) == nil {
					theme.ThemeBgURL = strings.TrimRight(urlPrefix, "/") + "/" + fn
					break
				}
			}
		}
	}
	return theme
}

func isChromePicName(nameLower string) bool {
	for _, prefix := range []string{"!!stage_bg", "!!frame_", "!!corner_", "!!official_logo", "!!footer_", "!!header_"} {
		if strings.HasPrefix(nameLower, prefix) {
			return true
		}
	}
	return false
}

func extractForegroundImage(entryMap map[string]*zip.File, pics []picInfo, rels map[string]relEntry, slidePath, mediaOutDir, urlPrefix string, slideNum int) string {
	if mediaOutDir == "" || urlPrefix == "" {
		return ""
	}
	// Pass 1 prefers user-uploaded photos (non-"!!"), Pass 2 allows named foreground graphics like !!xpansion_hero or !!winner_medal.
	for pass := 0; pass < 2; pass++ {
		for _, pic := range pics {
			nameLower := strings.ToLower(pic.Name)
			if isChromePicName(nameLower) || (pic.CX >= 11000000 && pic.CY >= 6000000) {
				continue
			}
			if pic.CX > 0 && pic.CY > 0 && (pic.CX < 500000 || pic.CY < 500000) {
				continue
			}
			isNamedBang := strings.HasPrefix(nameLower, "!!")
			if pass == 0 && isNamedBang {
				continue
			}
			rel, ok := rels[pic.RelID]
			if !ok {
				continue
			}
			mediaPath := resolveZipRelPath(slidePath, rel.Target)
			zf := entryMap[mediaPath]
			if zf == nil {
				continue
			}
			data, err := readZipEntry(zf)
			if err != nil || len(data) == 0 {
				continue
			}
			mimeType := http.DetectContentType(data)
			var ext string
			switch mimeType {
			case "image/png":
				ext = ".png"
			case "image/jpeg":
				ext = ".jpg"
			case "image/webp":
				ext = ".webp"
			case "image/gif":
				ext = ".gif"
			default:
				continue
			}
			if err := os.MkdirAll(mediaOutDir, 0755); err != nil {
				return ""
			}
			fn := fmt.Sprintf("slide_%03d%s", slideNum, ext)
			dst := filepath.Join(mediaOutDir, fn)
			if err := os.WriteFile(dst, data, 0644); err != nil {
				return ""
			}
			return strings.TrimRight(urlPrefix, "/") + "/" + fn
		}
	}
	return ""
}

func classifySlide(slideNum int, blocks []textBlock, notes, imgURL string) ParsedSlide {
	ps := ParsedSlide{
		SlideNumber: slideNum,
		Bullets:     make([]string, 0),
		Notes:       strings.TrimSpace(notes),
		ImageURL:    imgURL,
		LayoutHint:  "CONTENT",
	}

	if len(blocks) == 0 {
		ps.Title = fmt.Sprintf("Slide %d", slideNum)
		if imgURL != "" {
			ps.LayoutHint = "SPLIT_IMAGE"
		}
		return ps
	}

	sort.SliceStable(blocks, func(i, j int) bool {
		if abs64(blocks[i].Y-blocks[j].Y) < 180000 {
			return blocks[i].X < blocks[j].X
		}
		return blocks[i].Y < blocks[j].Y
	})

	// Filter noisy repeating brand footers at bottom edge
	cleaned := make([]textBlock, 0, len(blocks))
	for _, b := range blocks {
		joined := strings.Join(b.Lines, " ")
		if b.PHType == "sldnum" || b.PHType == "ftr" {
			continue
		}
		if strings.Contains(joined, "www.elokprinting.com") && len(blocks) > 2 {
			continue
		}
		if b.Y > 6200000 && len(joined) <= 6 && isAllDigits(joined) {
			continue
		}
		cleaned = append(cleaned, b)
	}
	if len(cleaned) == 0 {
		cleaned = blocks
	}

	titleIdx := -1
	bestScore := -1
	for i, b := range cleaned {
		nameLow := strings.ToLower(b.Name)
		score := b.MaxFontPt
		if b.PHType == "title" || b.PHType == "ctrtitle" {
			score += 40
		}
		if strings.Contains(nameLow, "!!rd_title") || strings.Contains(nameLow, "!!w_title") || strings.Contains(nameLow, "!!tb_heading") {
			score += 55
		}
		if strings.Contains(nameLow, "header_badge") || strings.Contains(nameLow, "kicker") {
			score -= 25
		}
		if b.Y < 2400000 {
			score += 12
		}
		if len(strings.Join(b.Lines, " ")) > 140 {
			score -= 10
		}
		if score > bestScore {
			bestScore = score
			titleIdx = i
		}
	}

	if titleIdx >= 0 {
		ps.Title = cleaned[titleIdx].Lines[0]
		if len(cleaned[titleIdx].Lines) > 1 {
			ps.Subtitle = strings.Join(cleaned[titleIdx].Lines[1:], " · ")
		}
	}

	seenLines := map[string]bool{}
	if ps.Title != "" {
		seenLines[ps.Title] = true
	}

	// Merge adjacent same-row siblings from distinct shapes in the SAME column (e.g. "07.30" + "Kedatangan & Presensi")
	type rowItem struct {
		blockIdx int
		y        int64
		x        int64
		merged   bool
		text     string
	}
	var rowItems []rowItem

	for i, b := range cleaned {
		if i == titleIdx {
			continue
		}
		nameLow := strings.ToLower(b.Name)
		for _, line := range b.Lines {
			if line == "" || seenLines[line] {
				continue
			}
			if strings.Contains(nameLow, "header_badge") {
				ps.Badge = line
				seenLines[line] = true
				continue
			}
			if strings.Contains(nameLow, "kicker") {
				if ps.Subtitle == "" {
					ps.Subtitle = line
				} else if ps.Badge == "" {
					ps.Badge = line
				}
				seenLines[line] = true
				continue
			}
			if ps.Badge == "" && b.Y < 1100000 && len([]rune(line)) <= 48 && titleIdx >= 0 && b.Y <= cleaned[titleIdx].Y {
				ps.Badge = line
				seenLines[line] = true
				continue
			}
			if ps.Subtitle == "" && (b.PHType == "subtitle" || (len(b.Lines) == 1 && titleIdx >= 0 && len(cleaned) <= 4 && len([]rune(line)) <= 90)) {
				ps.Subtitle = line
				seenLines[line] = true
				continue
			}
			seenLines[line] = true
			if len(rowItems) > 0 &&
				!rowItems[len(rowItems)-1].merged &&
				rowItems[len(rowItems)-1].blockIdx != i &&
				abs64(rowItems[len(rowItems)-1].y-b.Y) < 110000 &&
				b.X > rowItems[len(rowItems)-1].x &&
				(b.X-rowItems[len(rowItems)-1].x) < 2800000 &&
				len([]rune(rowItems[len(rowItems)-1].text)) < 24 {
				rowItems[len(rowItems)-1].blockIdx = i
				rowItems[len(rowItems)-1].merged = true
				rowItems[len(rowItems)-1].text += " · " + line
			} else {
				rowItems = append(rowItems, rowItem{blockIdx: i, y: b.Y, x: b.X, text: line})
			}
		}
	}
	for _, ri := range rowItems {
		if len(ps.Bullets) < 36 {
			ps.Bullets = append(ps.Bullets, ri.text)
		}
	}

	if ps.Title == "" {
		if len(ps.Bullets) > 0 {
			ps.Title = ps.Bullets[0]
			ps.Bullets = ps.Bullets[1:]
		} else {
			ps.Title = fmt.Sprintf("Slide %d", slideNum)
		}
	}

	if imgURL != "" {
		ps.LayoutHint = "SPLIT_IMAGE"
	} else if len(ps.Bullets) == 0 {
		ps.LayoutHint = "HERO"
	}

	return ps
}

func collapseSpaces(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func abs64(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}

func isAllDigits(s string) bool {
	s = strings.TrimSpace(s)
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
