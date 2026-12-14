package spreadsheet

import (
	"archive/zip"
	"bytes"
	"encoding/csv"
	"encoding/xml"
	"fmt"
	"io"
	"path"
	"strconv"
	"strings"
)

// ParseTableFile parses rows from an uploaded .xlsx or .csv file into [][]string.
func ParseTableFile(filename string, raw []byte) ([][]string, error) {
	ext := strings.ToLower(path.Ext(strings.TrimSpace(filename)))
	if ext == ".csv" || ext == ".tsv" || ext == ".txt" {
		return parseCSVBytes(raw)
	}
	if ext == ".xlsx" {
		return parseXLSXBytes(raw)
	}
	// Try XLSX first, then CSV fallback
	if bytes.HasPrefix(raw, []byte("PK")) {
		return parseXLSXBytes(raw)
	}
	return parseCSVBytes(raw)
}

func parseCSVBytes(raw []byte) ([][]string, error) {
	clean := bytes.TrimPrefix(raw, []byte("\xef\xbb\xbf"))
	firstLine := string(bytes.SplitN(clean, []byte("\n"), 2)[0])
	comma := ','
	if strings.Count(firstLine, ";") > strings.Count(firstLine, ",") {
		comma = ';'
	} else if strings.Count(firstLine, "\t") > strings.Count(firstLine, ",") {
		comma = '\t'
	}

	r := csv.NewReader(bytes.NewReader(clean))
	r.Comma = comma
	r.FieldsPerRecord = -1
	r.LazyQuotes = true
	records, err := r.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("gagal membaca CSV: %w", err)
	}
	return records, nil
}

func parseXLSXBytes(raw []byte) ([][]string, error) {
	zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		return nil, fmt.Errorf("file Excel (.xlsx) tidak valid: %w", err)
	}

	entries := make(map[string]*zip.File, len(zr.File))
	for _, f := range zr.File {
		entries[strings.TrimPrefix(path.Clean(strings.ReplaceAll(f.Name, "\\", "/")), "/")] = f
	}

	shared := readSharedStrings(entries["xl/sharedStrings.xml"])
	sheetPath := resolveFirstWorksheet(entries)
	zf := entries[sheetPath]
	if zf == nil {
		return nil, fmt.Errorf("tidak ditemukan lembar kerja di dalam file .xlsx")
	}

	rc, err := zf.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	data, err := io.ReadAll(io.LimitReader(rc, 25*1024*1024))
	if err != nil {
		return nil, err
	}

	return decodeSheetXML(data, shared), nil
}

func readSharedStrings(zf *zip.File) []string {
	if zf == nil {
		return nil
	}
	rc, err := zf.Open()
	if err != nil {
		return nil
	}
	defer rc.Close()
	b, err := io.ReadAll(io.LimitReader(rc, 25*1024*1024))
	if err != nil {
		return nil
	}

	dec := xml.NewDecoder(bytes.NewReader(b))
	var list []string
	var inSI, inT bool
	var buf strings.Builder
	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		switch el := tok.(type) {
		case xml.StartElement:
			if el.Name.Local == "si" {
				inSI = true
				buf.Reset()
			} else if inSI && el.Name.Local == "t" {
				inT = true
			}
		case xml.CharData:
			if inT {
				buf.Write(el)
			}
		case xml.EndElement:
			if el.Name.Local == "t" {
				inT = false
			} else if el.Name.Local == "si" && inSI {
				list = append(list, buf.String())
				inSI = false
			}
		}
	}
	return list
}

func resolveFirstWorksheet(entries map[string]*zip.File) string {
	for candidate := range entries {
		if candidate == "xl/worksheets/sheet1.xml" {
			return candidate
		}
	}
	for candidate := range entries {
		if strings.HasPrefix(candidate, "xl/worksheets/sheet") && strings.HasSuffix(candidate, ".xml") {
			return candidate
		}
	}
	return ""
}

func colIndexFromRef(ref string) int {
	col := 0
	for _, r := range strings.ToUpper(ref) {
		if r >= 'A' && r <= 'Z' {
			col = col*26 + int(r-'A'+1)
		} else {
			break
		}
	}
	if col <= 0 {
		return 0
	}
	return col - 1
}

func decodeSheetXML(data []byte, shared []string) [][]string {
	dec := xml.NewDecoder(bytes.NewReader(data))
	var rows [][]string
	var curRow []string
	var inRow, inCell, inVal, inInlineT bool
	var cellType, cellRef string
	var valBuf strings.Builder

	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		switch el := tok.(type) {
		case xml.StartElement:
			switch el.Name.Local {
			case "row":
				inRow = true
				curRow = nil
			case "c":
				if inRow {
					inCell = true
					cellType = ""
					cellRef = ""
					valBuf.Reset()
					for _, a := range el.Attr {
						if a.Name.Local == "t" {
							cellType = a.Value
						} else if a.Name.Local == "r" {
							cellRef = a.Value
						}
					}
				}
			case "v":
				if inCell {
					inVal = true
					valBuf.Reset()
				}
			case "t":
				if inCell {
					inInlineT = true
				}
			}
		case xml.CharData:
			if inVal || inInlineT {
				valBuf.Write(el)
			}
		case xml.EndElement:
			switch el.Name.Local {
			case "v":
				inVal = false
			case "t":
				inInlineT = false
			case "c":
				if inCell {
					val := strings.TrimSpace(valBuf.String())
					if cellType == "s" {
						if idx, err := strconv.Atoi(val); err == nil && idx >= 0 && idx < len(shared) {
							val = strings.TrimSpace(shared[idx])
						}
					}
					idx := colIndexFromRef(cellRef)
					for len(curRow) <= idx {
						curRow = append(curRow, "")
					}
					curRow[idx] = val
					inCell = false
				}
			case "row":
				if inRow {
					rows = append(rows, curRow)
					inRow = false
				}
			}
		}
	}
	return rows
}

// BuildSimpleXLSX generates a minimal valid .xlsx spreadsheet in memory so users can download ready-to-edit Excel templates.
func BuildSimpleXLSX(sheetName string, rows [][]string) ([]byte, error) {
	if strings.TrimSpace(sheetName) == "" {
		sheetName = "Data"
	}
	var sb bytes.Buffer
	zw := zip.NewWriter(&sb)

	var sheetXML strings.Builder
	sheetXML.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`)
	sheetXML.WriteString(`<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData>`)
	for rIdx, row := range rows {
		rowNum := rIdx + 1
		sheetXML.WriteString(fmt.Sprintf(`<row r="%d">`, rowNum))
		for cIdx, val := range row {
			ref := colNameFromIndex(cIdx) + strconv.Itoa(rowNum)
			var esc bytes.Buffer
			_ = xml.EscapeText(&esc, []byte(val))
			sheetXML.WriteString(fmt.Sprintf(`<c r="%s" t="inlineStr"><is><t>%s</t></is></c>`, ref, esc.String()))
		}
		sheetXML.WriteString(`</row>`)
	}
	sheetXML.WriteString(`</sheetData></worksheet>`)

	var escSheet bytes.Buffer
	_ = xml.EscapeText(&escSheet, []byte(sheetName))

	files := map[string]string{
		"[Content_Types].xml": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">
  <Default Extension="rels" ContentType="application/vnd.openxmlformats-officedocument.relationships+xml"/>
  <Default Extension="xml" ContentType="application/xml"/>
  <Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/>
  <Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>
</Types>`,
		"_rels/.rels": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
  <Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/>
</Relationships>`,
		"xl/workbook.xml": fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">
  <sheets><sheet name="%s" sheetId="1" r:id="rId1"/></sheets>
</workbook>`, escSheet.String()),
		"xl/_rels/workbook.xml.rels": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
  <Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/>
</Relationships>`,
		"xl/worksheets/sheet1.xml": sheetXML.String(),
	}

	for name, content := range files {
		w, err := zw.Create(name)
		if err != nil {
			return nil, err
		}
		if _, err := w.Write([]byte(content)); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return sb.Bytes(), nil
}

func colNameFromIndex(idx int) string {
	res := ""
	n := idx + 1
	for n > 0 {
		rem := (n - 1) % 26
		res = string(rune('A'+rem)) + res
		n = (n - 1) / 26
	}
	return res
}
