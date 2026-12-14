package pptx

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func buildSyntheticPPTX(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)

	files := map[string]string{
		"ppt/presentation.xml": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<p:presentation xmlns:p="http://schemas.openxmlformats.org/presentationml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">
  <p:sldIdLst>
    <p:sldId id="256" r:id="rId2"/>
    <p:sldId id="257" r:id="rId1"/>
  </p:sldIdLst>
</p:presentation>`,
		"ppt/_rels/presentation.xml.rels": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
  <Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/slide" Target="slides/slide2.xml"/>
  <Relationship Id="rId2" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/slide" Target="slides/slide1.xml"/>
</Relationships>`,
		"ppt/slides/slide1.xml": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<p:sld xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" xmlns:p="http://schemas.openxmlformats.org/presentationml/2006/main">
  <p:cSld><p:spTree>
    <p:sp><p:nvSpPr><p:cNvPr id="2" name="Title"/><p:nvPr><p:ph type="ctrTitle"/></p:nvPr></p:nvSpPr>
      <p:spPr><a:xfrm><a:off x="500000" y="1800000"/></a:xfrm></p:spPr>
      <p:txBody><a:p><a:r><a:rPr sz="4400"/><a:t>Judul Pembuka Acara</a:t></a:r></a:p></p:txBody>
    </p:sp>
    <p:sp><p:nvSpPr><p:cNvPr id="3" name="Sub"/><p:nvPr><p:ph type="subTitle"/></p:nvPr></p:nvSpPr>
      <p:spPr><a:xfrm><a:off x="500000" y="3400000"/></a:xfrm></p:spPr>
      <p:txBody><a:p><a:r><a:rPr sz="2000"/><a:t>Subjudul Resmi 2027</a:t></a:r></a:p></p:txBody>
    </p:sp>
  </p:spTree></p:cSld>
</p:sld>`,
		"ppt/slides/slide2.xml": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<p:sld xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" xmlns:p="http://schemas.openxmlformats.org/presentationml/2006/main">
  <p:cSld><p:spTree>
    <p:sp><p:nvSpPr><p:cNvPr id="2" name="Title"/><p:nvPr><p:ph type="title"/></p:nvPr></p:nvSpPr>
      <p:spPr><a:xfrm><a:off x="500000" y="800000"/></a:xfrm></p:spPr>
      <p:txBody><a:p><a:r><a:rPr sz="3200"/><a:t>Agenda Strategis</a:t></a:r></a:p></p:txBody>
    </p:sp>
    <p:sp><p:nvSpPr><p:cNvPr id="3" name="Body"/><p:nvPr/></p:nvSpPr>
      <p:spPr><a:xfrm><a:off x="500000" y="2000000"/></a:xfrm></p:spPr>
      <p:txBody>
        <a:p><a:r><a:rPr sz="1800"/><a:t>Poin Pertama Ekspansi</a:t></a:r></a:p>
        <a:p><a:r><a:rPr sz="1800"/><a:t>Poin Kedua Kolaborasi</a:t></a:r></a:p>
      </p:txBody>
    </p:sp>
  </p:spTree></p:cSld>
</p:sld>`,
		"ppt/slides/_rels/slide2.xml.rels": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
  <Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/notesSlide" Target="../notesSlides/notesSlide2.xml"/>
</Relationships>`,
		"ppt/notesSlides/notesSlide2.xml": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<p:notes xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" xmlns:p="http://schemas.openxmlformats.org/presentationml/2006/main">
  <p:cSld><p:spTree>
    <p:sp><p:nvSpPr><p:cNvPr id="2" name="Notes"/><p:nvPr><p:ph type="body"/></p:nvPr></p:nvSpPr>
      <p:txBody><a:p><a:r><a:t>Catatan MC saat transisi ke agenda strategis.</a:t></a:r></a:p></p:txBody>
    </p:sp>
  </p:spTree></p:cSld>
</p:notes>`,
	}

	for name, content := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestParsePPTXSyntheticAndWorkspaceDecks(t *testing.T) {
	raw := buildSyntheticPPTX(t)
	slides, err := ParsePPTX(bytes.NewReader(raw), int64(len(raw)), "", "")
	if err != nil {
		t.Fatalf("ParsePPTX synthetic failed: %v", err)
	}
	if len(slides) != 2 {
		t.Fatalf("expected 2 slides, got %d", len(slides))
	}
	if slides[0].Title != "Judul Pembuka Acara" {
		t.Fatalf("unexpected slide 1 title: %q", slides[0].Title)
	}
	if slides[1].Notes == "" || len(slides[1].Bullets) != 2 {
		t.Fatalf("expected 2 bullets and speaker note on slide 2, got bullets=%v notes=%q", slides[1].Bullets, slides[1].Notes)
	}

	// Verify real workspace deck if present
	realPath := filepath.Join("..", "..", "..", "..", "ELOK_2027_XPANSION_Annual_Meeting.pptx")
	if st, err := os.Stat(realPath); err == nil {
		f, err := os.Open(realPath)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		tmpOut := t.TempDir()
		realSlides, err := ParsePPTX(f, st.Size(), tmpOut, "/uploads/ppt/test")
		if err != nil {
			t.Fatalf("ParsePPTX real deck failed: %v", err)
		}
		if len(realSlides) != 35 {
			t.Fatalf("expected exact 35 slides from Annual Meeting PPTX, got %d", len(realSlides))
		}
		// Ensure slide 2 rundown merges time + description siblings cleanly into 10 rows
		if len(realSlides[1].Bullets) != 10 || !strings.Contains(realSlides[1].Bullets[0], "07.30") {
			t.Fatalf("expected 10 merged rundown rows starting with 07.30, got %d: %v", len(realSlides[1].Bullets), realSlides[1].Bullets)
		}
	}

	wisudaPath := filepath.Join("..", "..", "..", "..", "ELOK_2027_XPANSION_Wisuda_Awarding.pptx")
	if st, err := os.Stat(wisudaPath); err == nil {
		f, err := os.Open(wisudaPath)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		tmpOut := t.TempDir()
		wSlides, err := ParsePPTX(f, st.Size(), tmpOut, "/uploads/ppt/wisuda")
		if err != nil {
			t.Fatalf("ParsePPTX Wisuda deck failed: %v", err)
		}
		if len(wSlides) != 10 {
			t.Fatalf("expected 10 slides from Wisuda PPTX, got %d", len(wSlides))
		}
		if len(wSlides[0].Bullets) > 0 && wSlides[0].LayoutHint == "HERO" {
			t.Fatalf("slide 1 with %d bullets must not hide content behind HERO layout", len(wSlides[0].Bullets))
		}
	}
}
