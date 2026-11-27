package service

import (
	"archive/zip"
	"bytes"
	"context"
	_ "embed"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/google/uuid"
	"lms-backend/internal/models"
)

//go:embed templates/template_soal_lms.docx
var defaultTemplateDOCX []byte

var allowedImageExtensions = map[string]bool{
	".jpg":  true,
	".jpeg": true,
	".png":  true,
	".webp": true,
	".gif":  true,
	".svg":  true,
}

func sanitizeFilename(name string) string {
	reg := regexp.MustCompile(`[^a-zA-Z0-9_\-]+`)
	cleaned := reg.ReplaceAllString(name, "_")
	cleaned = strings.Trim(cleaned, "_")
	if cleaned == "" {
		return "bank_soal"
	}
	return cleaned
}

// GenerateQuestionTemplateDOCX mengalirkan berkas template Word .docx resmi untuk pengisian butir soal
func (s *AssessmentService) GenerateQuestionTemplateDOCX() ([]byte, string, error) {
	if len(defaultTemplateDOCX) > 0 {
		return defaultTemplateDOCX, "template_impor_bank_soal.docx", nil
	}

	// Fallback baca berkas langsung dari direktori templates jika embed kosong
	templatePath := filepath.Join("templates", "template_soal_lms.docx")
	if _, err := os.Stat(templatePath); err == nil {
		data, err := os.ReadFile(templatePath)
		if err == nil {
			return data, "template_impor_bank_soal.docx", nil
		}
	}

	return nil, "", errors.New("berkas template impor soal .docx tidak ditemukan di server")
}

// XML Structs untuk mengurai OpenXML WordprocessingML
type WDocument struct {
	XMLName xml.Name `xml:"document"`
	Body    WBody    `xml:"body"`
}

type WBody struct {
	Tables []WTable `xml:"tbl"`
}

type WTable struct {
	Rows []WRow `xml:"tr"`
}

type WRow struct {
	Cells []WCell `xml:"tc"`
}

type WCell struct {
	InnerXML []byte `xml:",innerxml"`
}

type RelsDocument struct {
	XMLName       xml.Name       `xml:"Relationships"`
	Relationships []Relationship `xml:"Relationship"`
}

type Relationship struct {
	ID     string `xml:"Id,attr"`
	Type   string `xml:"Type,attr"`
	Target string `xml:"Target,attr"`
}

// ommlNode merepresentasikan struktur pohon elemen Office Math Markup Language (OMML) pada berkas Word
type ommlNode struct {
	XMLName xml.Name
	Attrs   []xml.Attr
	Content []interface{} // string atau *ommlNode
}

func (n *ommlNode) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	n.XMLName = start.Name
	n.Attrs = start.Attr

	for {
		t, err := d.Token()
		if err != nil {
			if err == io.EOF {
				break
			}
			return err
		}

		switch elem := t.(type) {
		case xml.StartElement:
			child := &ommlNode{}
			if err := child.UnmarshalXML(d, elem); err != nil {
				return err
			}
			n.Content = append(n.Content, child)
		case xml.EndElement:
			if elem.Name == start.Name {
				return nil
			}
		case xml.CharData:
			text := string(elem)
			if text != "" {
				n.Content = append(n.Content, text)
			}
		}
	}
	return nil
}

func (n *ommlNode) findChild(localName string) *ommlNode {
	for _, c := range n.Content {
		if node, ok := c.(*ommlNode); ok {
			if node.XMLName.Local == localName {
				return node
			}
		}
	}
	return nil
}

func (n *ommlNode) findChildren(localName string) []*ommlNode {
	var res []*ommlNode
	for _, c := range n.Content {
		if node, ok := c.(*ommlNode); ok {
			if node.XMLName.Local == localName {
				res = append(res, node)
			}
		}
	}
	return res
}

func (n *ommlNode) getAttr(localName string) string {
	for _, a := range n.Attrs {
		if a.Name.Local == localName {
			return a.Value
		}
	}
	return ""
}

func (n *ommlNode) toText() string {
	var sb strings.Builder
	for _, c := range n.Content {
		if s, ok := c.(string); ok {
			sb.WriteString(s)
		} else if node, ok := c.(*ommlNode); ok {
			sb.WriteString(node.toText())
		}
	}
	return sb.String()
}

// nodeToLatex mengonversi pohon elemen rumus OMML Word menjadi representasi rumus standar LaTeX KaTeX
func nodeToLatex(n *ommlNode) string {
	if n == nil {
		return ""
	}

	local := n.XMLName.Local

	switch local {
	case "oMath", "oMathPara":
		var parts []string
		for _, c := range n.Content {
			if node, ok := c.(*ommlNode); ok {
				parts = append(parts, nodeToLatex(node))
			}
		}
		return strings.Join(parts, "")

	case "f": // Pecahan: \frac{pembilang}{penyebut}
		numNode := n.findChild("num")
		denNode := n.findChild("den")
		numStr := nodeToLatex(numNode)
		denStr := nodeToLatex(denNode)
		return fmt.Sprintf(`\frac{%s}{%s}`, numStr, denStr)

	case "num", "den", "e":
		var parts []string
		for _, c := range n.Content {
			if node, ok := c.(*ommlNode); ok {
				parts = append(parts, nodeToLatex(node))
			} else if s, ok := c.(string); ok {
				parts = append(parts, s)
			}
		}
		return strings.Join(parts, "")

	case "rad": // Bentuk Akar: \sqrt{e} atau \sqrt[deg]{e}
		eNode := n.findChild("e")
		degNode := n.findChild("deg")
		radPr := n.findChild("radPr")
		hideDeg := false
		if radPr != nil {
			degHideNode := radPr.findChild("degHide")
			if degHideNode != nil && (degHideNode.getAttr("val") == "1" || degHideNode.getAttr("val") == "on" || degHideNode.getAttr("val") == "true") {
				hideDeg = true
			}
		}
		degStr := ""
		if degNode != nil && !hideDeg {
			degStr = strings.TrimSpace(nodeToLatex(degNode))
		}
		eStr := nodeToLatex(eNode)
		if degStr != "" {
			return fmt.Sprintf(`\sqrt[%s]{%s}`, degStr, eStr)
		}
		return fmt.Sprintf(`\sqrt{%s}`, eStr)

	case "sSup": // Pangkat / Superscript: {base}^{sup}
		eNode := n.findChild("e")
		supNode := n.findChild("sup")
		eStr := nodeToLatex(eNode)
		supStr := nodeToLatex(supNode)
		return fmt.Sprintf(`{%s}^{%s}`, eStr, supStr)

	case "sSub": // Indeks bawah / Subscript: {base}_{sub}
		eNode := n.findChild("e")
		subNode := n.findChild("sub")
		eStr := nodeToLatex(eNode)
		subStr := nodeToLatex(subNode)
		return fmt.Sprintf(`{%s}_{%s}`, eStr, subStr)

	case "sSubSup": // Pangkat dan indeks bawah: {base}_{sub}^{sup}
		eNode := n.findChild("e")
		subNode := n.findChild("sub")
		supNode := n.findChild("sup")
		eStr := nodeToLatex(eNode)
		subStr := nodeToLatex(subNode)
		supStr := nodeToLatex(supNode)
		return fmt.Sprintf(`{%s}_{%s}^{%s}`, eStr, subStr, supStr)

	case "sPre": // Pre-sub-superscript: {}_{sub}^{sup}{base}
		subNode := n.findChild("sub")
		supNode := n.findChild("sup")
		eNode := n.findChild("e")
		return fmt.Sprintf(`{}_{%s}^{%s}{%s}`, nodeToLatex(subNode), nodeToLatex(supNode), nodeToLatex(eNode))

	case "d": // Kurung dinamis / Delimiter: \left( ... \right), \left[ ... \right], \left\{ ... \right\}
		begChr := "("
		endChr := ")"
		dPr := n.findChild("dPr")
		if dPr != nil {
			begNode := dPr.findChild("begChr")
			if begNode != nil && begNode.getAttr("val") != "" {
				begChr = begNode.getAttr("val")
			}
			endNode := dPr.findChild("endChr")
			if endNode != nil && endNode.getAttr("val") != "" {
				endChr = endNode.getAttr("val")
			}
		}
		var contentParts []string
		for _, c := range n.Content {
			if node, ok := c.(*ommlNode); ok {
				if node.XMLName.Local == "e" {
					contentParts = append(contentParts, nodeToLatex(node))
				}
			}
		}
		inner := strings.Join(contentParts, "")
		begLatex := begChr
		endLatex := endChr
		if begChr == "{" {
			begLatex = `\{`
		}
		if endChr == "}" {
			endLatex = `\}`
		}
		if begChr == "" {
			begLatex = "."
		}
		if endChr == "" {
			endLatex = "."
		}
		return fmt.Sprintf(`\left%s %s \right%s`, begLatex, inner, endLatex)

	case "m": // Matriks / Vektor kolom: \begin{matrix} ... \end{matrix}
		rows := n.findChildren("mr")
		var rowStrs []string
		for _, r := range rows {
			cells := r.findChildren("e")
			var cellStrs []string
			for _, cell := range cells {
				cellStrs = append(cellStrs, nodeToLatex(cell))
			}
			rowStrs = append(rowStrs, strings.Join(cellStrs, " & "))
		}
		return fmt.Sprintf(`\begin{matrix} %s \end{matrix}`, strings.Join(rowStrs, ` \\ `))

	case "nary": // Notasi Sigma (penjumlahan), Integral, Perkalian
		naryPr := n.findChild("naryPr")
		chr := `\int`
		if naryPr != nil {
			chrNode := naryPr.findChild("chr")
			if chrNode != nil {
				val := chrNode.getAttr("val")
				if val == "∑" {
					chr = `\sum`
				} else if val == "∏" {
					chr = `\prod`
				}
			}
		}
		subNode := n.findChild("sub")
		supNode := n.findChild("sup")
		eNode := n.findChild("e")
		subStr := nodeToLatex(subNode)
		supStr := nodeToLatex(supNode)
		eStr := nodeToLatex(eNode)
		if subStr != "" && supStr != "" {
			return fmt.Sprintf(`%s_{%s}^{%s}{%s}`, chr, subStr, supStr, eStr)
		} else if subStr != "" {
			return fmt.Sprintf(`%s_{%s}{%s}`, chr, subStr, eStr)
		}
		return fmt.Sprintf(`%s{%s}`, chr, eStr)

	case "acc": // Aksen & Vektor: \vec{e}, \bar{e}, \hat{e}, \dot{e}
		accPr := n.findChild("accPr")
		accChr := "⃗"
		if accPr != nil {
			chrNode := accPr.findChild("chr")
			if chrNode != nil && chrNode.getAttr("val") != "" {
				accChr = chrNode.getAttr("val")
			}
		}
		eNode := n.findChild("e")
		eStr := nodeToLatex(eNode)
		if accChr == "⃗" || accChr == "→" {
			return fmt.Sprintf(`\vec{%s}`, eStr)
		} else if accChr == "¯" || accChr == "-" {
			return fmt.Sprintf(`\bar{%s}`, eStr)
		} else if accChr == "^" {
			return fmt.Sprintf(`\hat{%s}`, eStr)
		} else if accChr == "˙" || accChr == "." {
			return fmt.Sprintf(`\dot{%s}`, eStr)
		} else if accChr == "¨" || accChr == ".." {
			return fmt.Sprintf(`\ddot{%s}`, eStr)
		}
		return fmt.Sprintf(`\vec{%s}`, eStr)

	case "bar": // Bar / Garis atas
		eNode := n.findChild("e")
		return fmt.Sprintf(`\overline{%s}`, nodeToLatex(eNode))

	case "groupChr": // Overbrace / Underbrace
		groupChrPr := n.findChild("groupChrPr")
		pos := "top"
		if groupChrPr != nil {
			posNode := groupChrPr.findChild("pos")
			if posNode != nil && posNode.getAttr("val") != "" {
				pos = posNode.getAttr("val")
			}
		}
		eNode := n.findChild("e")
		if pos == "bot" {
			return fmt.Sprintf(`\underbrace{%s}`, nodeToLatex(eNode))
		}
		return fmt.Sprintf(`\overbrace{%s}`, nodeToLatex(eNode))

	case "limLow": // Limit: \lim_{sub}{e}
		eNode := n.findChild("e")
		limNode := n.findChild("lim")
		return fmt.Sprintf(`\lim_{%s}{%s}`, nodeToLatex(limNode), nodeToLatex(eNode))

	case "limUpp": // Limit atas
		eNode := n.findChild("e")
		limNode := n.findChild("lim")
		return fmt.Sprintf(`\lim^{%s}{%s}`, nodeToLatex(limNode), nodeToLatex(eNode))

	case "eqArr": // Sistem persamaan
		var lineStrs []string
		for _, c := range n.Content {
			if node, ok := c.(*ommlNode); ok {
				if node.XMLName.Local == "e" {
					lineStrs = append(lineStrs, nodeToLatex(node))
				}
			}
		}
		return fmt.Sprintf(`\begin{aligned} %s \end{aligned}`, strings.Join(lineStrs, ` \\ `))

	case "t": // Teks rumus & simbol UTF-8
		return n.toText()

	case "r": // Math run
		var parts []string
		for _, c := range n.Content {
			if node, ok := c.(*ommlNode); ok {
				parts = append(parts, nodeToLatex(node))
			} else if s, ok := c.(string); ok {
				parts = append(parts, s)
			}
		}
		return strings.Join(parts, "")

	default:
		var parts []string
		for _, c := range n.Content {
			if node, ok := c.(*ommlNode); ok {
				parts = append(parts, nodeToLatex(node))
			} else if s, ok := c.(string); ok {
				parts = append(parts, s)
			}
		}
		return strings.Join(parts, "")
	}
}

// extractCellTextAndImages mengekstrak teks lengkap, rumus matematika (OMML ke LaTeX), tabel bersarang (Markdown), dan relasi berkas gambar dari dalam satu sel XML
func extractCellTextAndImages(cellXML []byte, relMap map[string]string) (string, []string) {
	decoder := xml.NewDecoder(bytes.NewReader(cellXML))
	var parts []string
	var images []string

	inTable := false
	var tableRows [][]string
	var currentRow []string
	var currentCellText []string

	inParagraph := false
	var currentP []string

	spaceRegex := regexp.MustCompile(`[ \t]+`)
	cleanInline := func(s string) string {
		return spaceRegex.ReplaceAllString(strings.TrimSpace(s), " ")
	}

	for {
		token, err := decoder.Token()
		if err != nil {
			break
		}

		switch elem := token.(type) {
		case xml.StartElement:
			local := elem.Name.Local
			if local == "tbl" && !inTable {
				inTable = true
				tableRows = nil
			} else if local == "tr" && inTable {
				currentRow = nil
			} else if local == "tc" && inTable {
				currentCellText = nil
			} else if local == "p" && !inTable {
				inParagraph = true
				currentP = nil
			} else if local == "p" && inTable {
				if len(currentCellText) > 0 {
					currentCellText = append(currentCellText, " ")
				}
			} else if local == "oMath" || local == "oMathPara" {
				node := &ommlNode{}
				if err := node.UnmarshalXML(decoder, elem); err == nil {
					latex := nodeToLatex(node)
					latex = strings.TrimSpace(latex)
					if latex != "" {
						mathStr := "$" + latex + "$"
						if inTable {
							currentCellText = append(currentCellText, mathStr)
						} else if inParagraph {
							currentP = append(currentP, mathStr)
						} else {
							parts = append(parts, mathStr)
						}
					}
				}
			} else if local == "t" {
				var t string
				if err := decoder.DecodeElement(&t, &elem); err == nil && t != "" {
					if inTable {
						currentCellText = append(currentCellText, t)
					} else if inParagraph {
						currentP = append(currentP, t)
					}
				}
			} else if local == "blip" {
				for _, attr := range elem.Attr {
					if attr.Name.Local == "embed" {
						if target, ok := relMap[attr.Value]; ok {
							images = append(images, target)
						}
					}
				}
			} else if local == "imagedata" {
				for _, attr := range elem.Attr {
					if attr.Name.Local == "id" {
						if target, ok := relMap[attr.Value]; ok {
							images = append(images, target)
						}
					}
				}
			} else if local == "br" {
				if inParagraph && !inTable {
					currentP = append(currentP, "\n")
				} else if inTable {
					currentCellText = append(currentCellText, " ")
				}
			}

		case xml.EndElement:
			local := elem.Name.Local
			if local == "tc" && inTable {
				cellStr := cleanInline(strings.Join(currentCellText, ""))
				currentRow = append(currentRow, cellStr)
				currentCellText = nil
			} else if local == "tr" && inTable {
				if len(currentRow) > 0 {
					tableRows = append(tableRows, currentRow)
				}
				currentRow = nil
			} else if local == "tbl" && inTable {
				// Format tabel bersarang sebagai Markdown table
				if len(tableRows) > 0 {
					var tblLines []string
					for rIdx, r := range tableRows {
						tblLines = append(tblLines, "| "+strings.Join(r, " | ")+" |")
						if rIdx == 0 {
							var sep []string
							for range r {
								sep = append(sep, "---")
							}
							tblLines = append(tblLines, "| "+strings.Join(sep, " | ")+" |")
						}
					}
					parts = append(parts, strings.Join(tblLines, "\n"))
				}
				inTable = false
				tableRows = nil
			} else if local == "p" && inParagraph && !inTable {
				pText := strings.TrimSpace(strings.Join(currentP, ""))
				if pText != "" {
					parts = append(parts, cleanInline(pText))
				}
				inParagraph = false
				currentP = nil
			}
		}
	}

	fullText := strings.Join(parts, "\n\n")

	// Pasca-proses pintasan penulisan linear matematika umum di dokumen Word
	// 1. Matriks vektor kolom linear Word: (█(3@-1)) -> $\begin{pmatrix} 3 \\ -1 \end{pmatrix}$
	matrixLinearRegex := regexp.MustCompile(`\(?█\(([^@\)]+)@([^@\)]+)\)\)?`)
	fullText = matrixLinearRegex.ReplaceAllString(fullText, `$\begin{pmatrix} $1 \\ $2 \end{pmatrix}$`)

	// 2. Vektor aksen panah kanan combining Unicode: T ⃗ -> $\vec{T}$
	vectorArrowRegex := regexp.MustCompile(`([A-Za-z])\s*\x{20D7}`)
	fullText = vectorArrowRegex.ReplaceAllString(fullText, `$\vec{$1}$`)

	// 3. Gabungkan inline math yang menempel rapat tanpa spasi ($a$$b$ -> $a$ $b$) agar tidak tertukar dengan block math ($$)
	doubleDollarFix := regexp.MustCompile(`\$(\s*)\$`)
	fullText = doubleDollarFix.ReplaceAllString(fullText, "$ $")

	return fullText, images
}

func isMarkedCorrectKey(k string) bool {
	k = strings.TrimSpace(strings.ToLower(k))
	return k == "v" || k == "x" || k == "1" || k == "true" || k == "ya" || k == "benar"
}

// ValidateQuestionImport memvalidasi naskah soal dari berkas Word .docx tanpa menyimpan ke database (dry-run)
func (s *AssessmentService) ValidateQuestionImport(ctx context.Context, bankID string, fileBytes []byte, filename string) (*models.ValidateQuestionImportResponse, error) {
	if _, err := s.repo.GetQuestionBankByID(ctx, bankID); err != nil {
		return nil, errors.New("bank soal tujuan tidak ditemukan")
	}

	ext := strings.ToLower(filepath.Ext(filename))
	if ext != ".docx" {
		return nil, errors.New("format berkas tidak didukung. Harap unggah berkas naskah Microsoft Word berekstensi .docx")
	}

	zipReader, err := zip.NewReader(bytes.NewReader(fileBytes), int64(len(fileBytes)))
	if err != nil {
		return nil, fmt.Errorf("berkas .docx tidak valid atau rusak: %w", err)
	}

	sessionID := uuid.New().String()
	stagingDir := filepath.Join(s.repo.UploadDir(), "tmp_import", sessionID)
	mediaStagingDir := filepath.Join(stagingDir, "media")
	_ = os.MkdirAll(mediaStagingDir, 0755)

	// 1. Ekstrak peta relasi ID media
	relMap := make(map[string]string)
	for _, f := range zipReader.File {
		if f.Name == "word/_rels/document.xml.rels" {
			rc, err := f.Open()
			if err == nil {
				data, _ := io.ReadAll(rc)
				rc.Close()
				var rels RelsDocument
				if err := xml.Unmarshal(data, &rels); err == nil {
					for _, r := range rels.Relationships {
						relMap[r.ID] = r.Target
					}
				}
			}
			break
		}
	}

	// 2. Ekstrak seluruh berkas gambar dari word/media/ ke staging folder
	hasImages := false
	for _, f := range zipReader.File {
		slashName := filepath.ToSlash(f.Name)
		lowerName := strings.ToLower(slashName)

		if strings.HasPrefix(lowerName, "word/media/") || strings.HasPrefix(lowerName, "media/") {
			extImg := strings.ToLower(filepath.Ext(slashName))
			if allowedImageExtensions[extImg] {
				baseName := filepath.Base(slashName)
				targetPath := filepath.Join(mediaStagingDir, baseName)

				rc, err := f.Open()
				if err == nil {
					outFile, err := os.Create(targetPath)
					if err == nil {
						_, _ = io.Copy(outFile, rc)
						outFile.Close()
						hasImages = true
					}
					rc.Close()
				}
			}
		}
	}

	// 3. Baca word/document.xml
	var docXMLBytes []byte
	for _, f := range zipReader.File {
		if f.Name == "word/document.xml" {
			rc, err := f.Open()
			if err == nil {
				docXMLBytes, _ = io.ReadAll(rc)
				rc.Close()
			}
			break
		}
	}

	if len(docXMLBytes) == 0 {
		_ = os.RemoveAll(stagingDir)
		return nil, errors.New("berkas naskah word/document.xml tidak ditemukan di dalam dokumen .docx")
	}

	var doc WDocument
	if err := xml.Unmarshal(docXMLBytes, &doc); err != nil {
		_ = os.RemoveAll(stagingDir)
		return nil, fmt.Errorf("gagal mengurai struktur XML dokumen word: %w", err)
	}

	if len(doc.Body.Tables) == 0 {
		_ = os.RemoveAll(stagingDir)
		return nil, errors.New("tidak ditemukan tabel soal di dalam dokumen Word. Pastikan menggunakan template resmi")
	}

	parsedRows := make([]models.QuestionImportRow, 0)

	// 4. Proses Tabel 1: Pilihan Ganda (PG 1)
	tbl1 := doc.Body.Tables[0]
	type pgCollector struct {
		No         string
		Prompt     string
		Images     []string
		Options    map[string]string
		OptImages  map[string]string
		CorrectKey string
	}

	var currentPG *pgCollector

	commitPG := func() {
		if currentPG == nil {
			return
		}
		promptTrimmed := strings.TrimSpace(currentPG.Prompt)
		hasAnyOption := len(currentPG.Options) > 0

		// Abaikan baris placeholder kosong jika teks soal kosong dan seluruh opsi kosong
		if promptTrimmed == "" && !hasAnyOption {
			currentPG = nil
			return
		}

		row := models.QuestionImportRow{
			RowNumber:   len(parsedRows) + 1,
			Type:        "multiple_choice",
			Prompt:      promptTrimmed,
			OptionA:     currentPG.Options["A"],
			OptionB:     currentPG.Options["B"],
			OptionC:     currentPG.Options["C"],
			OptionD:     currentPG.Options["D"],
			OptionE:     currentPG.Options["E"],
			CorrectKey:  currentPG.CorrectKey,
			Explanation: "",
			IsValid:     true,
			Errors:      make([]string, 0),
		}

		// Atur stimulus gambar utama
		if len(currentPG.Images) > 0 {
			row.ImageFile = filepath.Base(currentPG.Images[0])
			// Jika stimulus memiliki lebih dari satu gambar, sematkan gambar lanjutan sebagai tag Markdown
			if len(currentPG.Images) > 1 {
				for i := 1; i < len(currentPG.Images); i++ {
					row.Prompt += fmt.Sprintf("\n\n![gambar](%s)", filepath.Base(currentPG.Images[i]))
				}
			}
		}

		// Atur gambar pilihan jawaban
		row.OptionAImage = filepath.Base(currentPG.OptImages["A"])
		row.OptionBImage = filepath.Base(currentPG.OptImages["B"])
		row.OptionCImage = filepath.Base(currentPG.OptImages["C"])
		row.OptionDImage = filepath.Base(currentPG.OptImages["D"])
		row.OptionEImage = filepath.Base(currentPG.OptImages["E"])

		// Validasi kelengkapan soal pilihan ganda
		if row.Prompt == "" {
			row.Errors = append(row.Errors, "Teks stimulus atau naskah pertanyaan tidak boleh kosong")
		}

		optCount := 0
		for _, key := range []string{"A", "B", "C", "D", "E"} {
			if strings.TrimSpace(currentPG.Options[key]) != "" || currentPG.OptImages[key] != "" {
				optCount++
			}
		}
		if optCount < 2 {
			row.Errors = append(row.Errors, "Soal pilihan ganda minimal harus memiliki 2 pilihan jawaban (A dan B)")
		}

		if row.CorrectKey == "" {
			row.Errors = append(row.Errors, "Kunci jawaban belum ditentukan (beri tanda 'v' pada kolom KUNCI untuk pilihan yang benar)")
		}

		if len(row.Errors) > 0 {
			row.IsValid = false
		}

		parsedRows = append(parsedRows, row)
		currentPG = nil
	}

	for rIdx, row := range tbl1.Rows {
		if rIdx == 0 || len(row.Cells) < 6 {
			continue // Header row
		}

		noText, _ := extractCellTextAndImages(row.Cells[0].InnerXML, relMap)
		soalText, soalImages := extractCellTextAndImages(row.Cells[1].InnerXML, relMap)
		opsiText, _ := extractCellTextAndImages(row.Cells[3].InnerXML, relMap)
		jawabanText, jwbImages := extractCellTextAndImages(row.Cells[4].InnerXML, relMap)
		kunciText, _ := extractCellTextAndImages(row.Cells[5].InnerXML, relMap)

		noTrim := strings.TrimSpace(noText)
		opsiKey := strings.ToUpper(strings.TrimSpace(opsiText))

		// Nomor baru mengawali butir soal baru
		if noTrim != "" {
			commitPG()
			currentPG = &pgCollector{
				No:        noTrim,
				Prompt:    soalText,
				Images:    soalImages,
				Options:   make(map[string]string),
				OptImages: make(map[string]string),
			}
		}

		if currentPG != nil && opsiKey != "" {
			if strings.TrimSpace(jawabanText) != "" {
				currentPG.Options[opsiKey] = strings.TrimSpace(jawabanText)
			}
			if len(jwbImages) > 0 {
				currentPG.OptImages[opsiKey] = jwbImages[0]
			}
			if isMarkedCorrectKey(kunciText) {
				currentPG.CorrectKey = opsiKey
			}
		}
	}
	commitPG()

	// 5. Proses Tabel 2: Soal Uraian / Esai (Jika Ada)
	if len(doc.Body.Tables) > 1 {
		tbl2 := doc.Body.Tables[1]
		for rIdx, row := range tbl2.Rows {
			if rIdx == 0 || len(row.Cells) < 4 {
				continue // Header row
			}

			noText, _ := extractCellTextAndImages(row.Cells[0].InnerXML, relMap)
			soalText, soalImages := extractCellTextAndImages(row.Cells[1].InnerXML, relMap)
			jawabanText, _ := extractCellTextAndImages(row.Cells[3].InnerXML, relMap)

			noTrim := strings.TrimSpace(noText)
			soalTrim := strings.TrimSpace(soalText)

			// Abaikan baris placeholder kosong jika teks soal kosong
			if noTrim == "" && soalTrim == "" {
				continue
			}
			if soalTrim == "" {
				continue
			}

			essayRow := models.QuestionImportRow{
				RowNumber:   len(parsedRows) + 1,
				Type:        "essay",
				Prompt:      soalTrim,
				Explanation: strings.TrimSpace(jawabanText),
				IsValid:     true,
				Errors:      make([]string, 0),
			}

			if len(soalImages) > 0 {
				essayRow.ImageFile = filepath.Base(soalImages[0])
				if len(soalImages) > 1 {
					for i := 1; i < len(soalImages); i++ {
						essayRow.Prompt += fmt.Sprintf("\n\n![gambar](%s)", filepath.Base(soalImages[i]))
					}
				}
			}

			if essayRow.Prompt == "" {
				essayRow.Errors = append(essayRow.Errors, "Teks stimulus atau naskah pertanyaan esai tidak boleh kosong")
				essayRow.IsValid = false
			}

			parsedRows = append(parsedRows, essayRow)
		}
	}

	if len(parsedRows) == 0 {
		_ = os.RemoveAll(stagingDir)
		return nil, errors.New("tidak ada butir soal yang berhasil dibaca. Pastikan tabel soal telah terisi dan format sesuai template")
	}

	validCount := 0
	invalidCount := 0
	for _, r := range parsedRows {
		if r.IsValid {
			validCount++
		} else {
			invalidCount++
		}
	}

	return &models.ValidateQuestionImportResponse{
		SessionID:   sessionID,
		TotalRows:   len(parsedRows),
		ValidRows:   validCount,
		InvalidRows: invalidCount,
		HasImages:   hasImages,
		Rows:        parsedRows,
	}, nil
}

// ExecuteQuestionImport mengeksekusi penyimpanan butir soal hasil validasi ke database
func (s *AssessmentService) ExecuteQuestionImport(ctx context.Context, bankID string, req *models.ExecuteQuestionImportRequest) (*models.ExecuteQuestionImportResponse, error) {
	if _, err := s.repo.GetQuestionBankByID(ctx, bankID); err != nil {
		return nil, errors.New("bank soal tujuan tidak ditemukan")
	}

	if len(req.Rows) == 0 {
		return nil, errors.New("tidak ada butir soal yang dikirimkan untuk diimpor")
	}

	stagingDir := filepath.Join(s.repo.UploadDir(), "tmp_import", req.SessionID)
	mediaStagingDir := filepath.Join(stagingDir, "media")
	questionsDir := filepath.Join(s.repo.UploadDir(), "questions")
	_ = os.MkdirAll(questionsDir, 0755)

	// Helper menyalin berkas gambar dari folder staging ke uploads/questions/ permanen
	transferImage := func(filename string) (*string, error) {
		if filename == "" {
			return nil, nil
		}
		if strings.HasPrefix(filename, "/uploads/") || strings.HasPrefix(filename, "http://") || strings.HasPrefix(filename, "https://") {
			return &filename, nil
		}

		baseName := filepath.Base(filename)
		sourcePath := filepath.Join(mediaStagingDir, baseName)
		if _, err := os.Stat(sourcePath); err != nil {
			return nil, nil
		}

		ext := strings.ToLower(filepath.Ext(baseName))
		newFilename := fmt.Sprintf("img-%s%s", uuid.New().String(), ext)
		destPath := filepath.Join(questionsDir, newFilename)

		srcFile, err := os.Open(sourcePath)
		if err != nil {
			return nil, fmt.Errorf("buka berkas staging gambar: %w", err)
		}
		defer srcFile.Close()

		destFile, err := os.Create(destPath)
		if err != nil {
			return nil, fmt.Errorf("buat berkas tujuan gambar: %w", err)
		}
		defer destFile.Close()

		if _, err := io.Copy(destFile, srcFile); err != nil {
			return nil, fmt.Errorf("salin berkas gambar: %w", err)
		}

		relURL := fmt.Sprintf("/uploads/questions/%s", newFilename)
		return &relURL, nil
	}

	// Helper memproses gambar markdown di dalam teks prompt
	imgRegex := regexp.MustCompile(`!\[([^\]]*)\]\(([^)]+)\)`)
	processPromptImages := func(promptText string) string {
		return imgRegex.ReplaceAllStringFunc(promptText, func(match string) string {
			sub := imgRegex.FindStringSubmatch(match)
			if len(sub) == 3 {
				rawImg := sub[2]
				url, err := transferImage(rawImg)
				if err == nil && url != nil {
					return fmt.Sprintf("![%s](%s)", sub[1], *url)
				}
			}
			return match
		})
	}

	questionsToInsert := make([]models.CreateQuestionRequest, 0)
	skippedCount := 0

	for _, row := range req.Rows {
		if !row.IsValid {
			if !req.SkipErrors {
				return nil, fmt.Errorf("baris %d memuat kesalahan validasi. Harap perbaiki atau aktifkan lewati baris galat", row.RowNumber)
			}
			skippedCount++
			continue
		}

		var mediaType string = "none"
		var mediaURL *string = nil

		if row.ImageFile != "" {
			url, err := transferImage(row.ImageFile)
			if err != nil {
				return nil, fmt.Errorf("proses gambar soal baris %d: %w", row.RowNumber, err)
			}
			if url != nil {
				mediaType = "image"
				mediaURL = url
			}
		}

		finalPrompt := processPromptImages(row.Prompt)

		options := make([]models.QuestionOption, 0)
		if row.Type == "multiple_choice" {
			rawOptions := []struct {
				Key   string
				Text  string
				Image string
			}{
				{"A", row.OptionA, row.OptionAImage},
				{"B", row.OptionB, row.OptionBImage},
				{"C", row.OptionC, row.OptionCImage},
				{"D", row.OptionD, row.OptionDImage},
				{"E", row.OptionE, row.OptionEImage},
			}

			letters := []string{"A", "B", "C", "D", "E", "F", "G", "H", "I", "J"}
			for _, opt := range rawOptions {
				cleanText := strings.TrimSpace(opt.Text)
				cleanImg := strings.TrimSpace(opt.Image)
				if cleanText == "" && cleanImg == "" {
					continue
				}

				var optImgURL string
				if cleanImg != "" {
					u, err := transferImage(opt.Image)
					if err == nil && u != nil {
						optImgURL = *u
					}
				}

				assignedKey := opt.Key
				if len(options) < len(letters) {
					assignedKey = letters[len(options)]
				}

				options = append(options, models.QuestionOption{
					Key:       assignedKey,
					Text:      cleanText,
					ImageURL:  optImgURL,
					IsCorrect: opt.Key == row.CorrectKey,
				})
			}
		}

		var exp *string = nil
		if strings.TrimSpace(row.Explanation) != "" {
			trimmedExp := strings.TrimSpace(row.Explanation)
			exp = &trimmedExp
		}

		questionsToInsert = append(questionsToInsert, models.CreateQuestionRequest{
			Type:        row.Type,
			Prompt:      finalPrompt,
			MediaType:   mediaType,
			MediaURL:    mediaURL,
			Options:     options,
			Explanation: exp,
		})
	}

	replaceExisting := (req.Mode == "replace")
	inserted, err := s.repo.CreateQuestionsBatch(ctx, bankID, questionsToInsert, replaceExisting)
	if err != nil {
		return nil, fmt.Errorf("gagal menyimpan butir soal ke database: %w", err)
	}

	// Bersihkan folder staging
	if req.SessionID != "" {
		_ = os.RemoveAll(stagingDir)
	}

	return &models.ExecuteQuestionImportResponse{
		ImportedCount: inserted,
		SkippedCount:  skippedCount,
	}, nil
}

// ExportQuestionBankToDOCX mengekspor seluruh butir soal di dalam bank soal ke format dokumen Word (.docx)
func (s *AssessmentService) ExportQuestionBankToDOCX(ctx context.Context, bankID string) ([]byte, string, error) {
	detail, err := s.repo.GetQuestionBankByID(ctx, bankID)
	if err != nil {
		return nil, "", fmt.Errorf("bank soal tidak ditemukan: %w", err)
	}

	baseBytes, _, err := s.GenerateQuestionTemplateDOCX()
	if err != nil {
		return nil, "", fmt.Errorf("gagal memuat template dasar word: %w", err)
	}

	zipReader, err := zip.NewReader(bytes.NewReader(baseBytes), int64(len(baseBytes)))
	if err != nil {
		return nil, "", fmt.Errorf("gagal membaca arsip template: %w", err)
	}

	allFiles := make(map[string][]byte)
	for _, f := range zipReader.File {
		rc, err := f.Open()
		if err == nil {
			data, _ := io.ReadAll(rc)
			rc.Close()
			allFiles[f.Name] = data
		}
	}

	// Pisahkan butir soal PG dan Esai dengan urutan asli
	var pgQuestions []models.QuestionDetail
	var essayQuestions []models.QuestionDetail
	for _, q := range detail.Questions {
		if q.Type == "essay" {
			essayQuestions = append(essayQuestions, q)
		} else {
			pgQuestions = append(pgQuestions, q)
		}
	}

	// Peta media untuk relasi dan gambar
	nextRelID := 100
	addedMediaFiles := make(map[string][]byte) // zip entry path -> bytes
	mediaRelMap := make(map[string]string)     // media_url -> rId

	// Helper membaca gambar lokal server dan mendaftarkan relasi Word
	registerImage := func(mediaURL string) string {
		if mediaURL == "" {
			return ""
		}
		if rId, exists := mediaRelMap[mediaURL]; exists {
			return rId
		}

		cleanPath := strings.TrimPrefix(mediaURL, "/")
		cleanPath = strings.TrimPrefix(cleanPath, "uploads/")
		localPath := filepath.Join(s.repo.UploadDir(), cleanPath)

		imgBytes, err := os.ReadFile(localPath)
		if err != nil {
			return ""
		}

		ext := strings.ToLower(filepath.Ext(localPath))
		if ext == "" {
			ext = ".jpeg"
		}

		imgFilename := fmt.Sprintf("image_export_%d%s", nextRelID, ext)
		zipMediaPath := "word/media/" + imgFilename
		addedMediaFiles[zipMediaPath] = imgBytes

		rId := fmt.Sprintf("rId%d", nextRelID)
		nextRelID++
		mediaRelMap[mediaURL] = rId
		return rId
	}

	xmlEscape := func(s string) string {
		var buf bytes.Buffer
		_ = xml.EscapeText(&buf, []byte(s))
		return buf.String()
	}

	renderDrawingXML := func(rId string) string {
		if rId == "" {
			return ""
		}
		imgDocID := nextRelID + 1000
		return fmt.Sprintf(`<w:r><w:drawing><wp:inline distT="0" distB="0" distL="0" distR="0"><wp:extent cx="3600000" cy="2400000"/><wp:docPr id="%d" name="Gambar Soal"/><a:graphic xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main"><a:graphicData uri="http://schemas.openxmlformats.org/drawingml/2006/picture"><pic:pic xmlns:pic="http://schemas.openxmlformats.org/drawingml/2006/picture"><pic:nvPicPr><pic:cNvPr id="0" name="Picture"/><pic:cNvPicPr/></pic:nvPicPr><pic:blipFill><a:blip xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships" r:embed="%s"/><a:stretch><a:fillRect/></a:stretch></pic:blipFill><pic:spPr><a:xfrm><a:off x="0" y="0"/><a:ext cx="3600000" cy="2400000"/></a:xfrm><a:prstGeom prst="rect"><a:avLst/></a:prstGeom></pic:spPr></pic:pic></a:graphicData></a:graphic></wp:inline></w:drawing></w:r>`, imgDocID, rId)
	}

	renderRunsWithBreaks := func(text string) string {
		lines := strings.Split(text, "\n")
		var runs []string
		for idx, l := range lines {
			if idx > 0 {
				runs = append(runs, "<w:r><w:br/></w:r>")
			}
			runs = append(runs, fmt.Sprintf(`<w:r><w:rPr><w:sz w:val="18"/></w:rPr><w:t xml:space="preserve">%s</w:t></w:r>`, xmlEscape(l)))
		}
		return strings.Join(runs, "")
	}

	// 1. Siapkan baris XML Tabel 1 (Pilihan Ganda - JENIS = 1)
	var tbl1RowsXML strings.Builder
	tbl1RowsXML.WriteString(`<w:tr><w:trPr><w:tblHeader/></w:trPr>
<w:tc><w:tcPr><w:tcW w:w="559" w:type="dxa"/><w:shd w:val="clear" w:color="auto" w:fill="E2E8F0"/></w:tcPr><w:p><w:pPr><w:jc w:val="center"/></w:pPr><w:r><w:rPr><w:b/><w:sz w:val="18"/></w:rPr><w:t>NO</w:t></w:r></w:p></w:tc>
<w:tc><w:tcPr><w:tcW w:w="6521" w:type="dxa"/><w:shd w:val="clear" w:color="auto" w:fill="E2E8F0"/></w:tcPr><w:p><w:pPr><w:jc w:val="center"/></w:pPr><w:r><w:rPr><w:b/><w:sz w:val="18"/></w:rPr><w:t>SOAL</w:t></w:r></w:p></w:tc>
<w:tc><w:tcPr><w:tcW w:w="998" w:type="dxa"/><w:shd w:val="clear" w:color="auto" w:fill="E2E8F0"/></w:tcPr><w:p><w:pPr><w:jc w:val="center"/></w:pPr><w:r><w:rPr><w:b/><w:sz w:val="18"/></w:rPr><w:t>JENIS</w:t></w:r></w:p></w:tc>
<w:tc><w:tcPr><w:tcW w:w="703" w:type="dxa"/><w:shd w:val="clear" w:color="auto" w:fill="E2E8F0"/></w:tcPr><w:p><w:pPr><w:jc w:val="center"/></w:pPr><w:r><w:rPr><w:b/><w:sz w:val="18"/></w:rPr><w:t>OPSI</w:t></w:r></w:p></w:tc>
<w:tc><w:tcPr><w:tcW w:w="5245" w:type="dxa"/><w:shd w:val="clear" w:color="auto" w:fill="E2E8F0"/></w:tcPr><w:p><w:pPr><w:jc w:val="center"/></w:pPr><w:r><w:rPr><w:b/><w:sz w:val="18"/></w:rPr><w:t>JAWABAN</w:t></w:r></w:p></w:tc>
<w:tc><w:tcPr><w:tcW w:w="1276" w:type="dxa"/><w:shd w:val="clear" w:color="auto" w:fill="E2E8F0"/></w:tcPr><w:p><w:pPr><w:jc w:val="center"/></w:pPr><w:r><w:rPr><w:b/><w:sz w:val="18"/></w:rPr><w:t>KUNCI</w:t></w:r></w:p></w:tc>
</w:tr>`)

	if len(pgQuestions) == 0 {
		// Baris kosong jika bank soal belum memiliki PG
		tbl1RowsXML.WriteString(`<w:tr>
<w:tc><w:tcPr><w:tcW w:w="559" w:type="dxa"/></w:tcPr><w:p><w:pPr><w:jc w:val="center"/></w:pPr><w:r><w:rPr><w:sz w:val="18"/></w:rPr><w:t>1</w:t></w:r></w:p></w:tc>
<w:tc><w:tcPr><w:tcW w:w="6521" w:type="dxa"/></w:tcPr><w:p/></w:tc>
<w:tc><w:tcPr><w:tcW w:w="998" w:type="dxa"/></w:tcPr><w:p><w:pPr><w:jc w:val="center"/></w:pPr><w:r><w:rPr><w:sz w:val="18"/></w:rPr><w:t>1</w:t></w:r></w:p></w:tc>
<w:tc><w:tcPr><w:tcW w:w="703" w:type="dxa"/></w:tcPr><w:p><w:pPr><w:jc w:val="center"/></w:pPr><w:r><w:rPr><w:sz w:val="18"/></w:rPr><w:t>A</w:t></w:r></w:p></w:tc>
<w:tc><w:tcPr><w:tcW w:w="5245" w:type="dxa"/></w:tcPr><w:p/></w:tc>
<w:tc><w:tcPr><w:tcW w:w="1276" w:type="dxa"/></w:tcPr><w:p/></w:tc>
</w:tr>`)
	} else {
		for qIdx, q := range pgQuestions {
			qNum := qIdx + 1
			optList := q.Options
			if len(optList) == 0 {
				optList = []models.QuestionOption{
					{Key: "A", Text: ""},
					{Key: "B", Text: ""},
					{Key: "C", Text: ""},
					{Key: "D", Text: ""},
					{Key: "E", Text: ""},
				}
			}

			var promptDrawing string
			if q.MediaType == "image" && q.MediaURL != nil && *q.MediaURL != "" {
				rId := registerImage(*q.MediaURL)
				promptDrawing = renderDrawingXML(rId)
			}

			for optIdx, opt := range optList {
				var optDrawing string
				if opt.ImageURL != "" {
					rId := registerImage(opt.ImageURL)
					optDrawing = renderDrawingXML(rId)
				}

				kunciVal := ""
				if opt.IsCorrect {
					kunciVal = "v"
				}

				if optIdx == 0 {
					// Baris pertama butir soal (memuat No dan Soal)
					tbl1RowsXML.WriteString(fmt.Sprintf(`<w:tr>
<w:tc><w:tcPr><w:tcW w:w="559" w:type="dxa"/></w:tcPr><w:p><w:pPr><w:jc w:val="center"/></w:pPr><w:r><w:rPr><w:sz w:val="18"/></w:rPr><w:t>%d</w:t></w:r></w:p></w:tc>
<w:tc><w:tcPr><w:tcW w:w="6521" w:type="dxa"/></w:tcPr><w:p>%s%s</w:p></w:tc>
<w:tc><w:tcPr><w:tcW w:w="998" w:type="dxa"/></w:tcPr><w:p><w:pPr><w:jc w:val="center"/></w:pPr><w:r><w:rPr><w:sz w:val="18"/></w:rPr><w:t>1</w:t></w:r></w:p></w:tc>
<w:tc><w:tcPr><w:tcW w:w="703" w:type="dxa"/></w:tcPr><w:p><w:pPr><w:jc w:val="center"/></w:pPr><w:r><w:rPr><w:sz w:val="18"/></w:rPr><w:t>%s</w:t></w:r></w:p></w:tc>
<w:tc><w:tcPr><w:tcW w:w="5245" w:type="dxa"/></w:tcPr><w:p>%s%s</w:p></w:tc>
<w:tc><w:tcPr><w:tcW w:w="1276" w:type="dxa"/></w:tcPr><w:p><w:pPr><w:jc w:val="center"/></w:pPr><w:r><w:rPr><w:sz w:val="18"/></w:rPr><w:t>%s</w:t></w:r></w:p></w:tc>
</w:tr>`, qNum, renderRunsWithBreaks(q.Prompt), promptDrawing, opt.Key, renderRunsWithBreaks(opt.Text), optDrawing, kunciVal))
				} else {
					// Baris pilihan jawaban berikutnya
					tbl1RowsXML.WriteString(fmt.Sprintf(`<w:tr>
<w:tc><w:tcPr><w:tcW w:w="559" w:type="dxa"/></w:tcPr><w:p/></w:tc>
<w:tc><w:tcPr><w:tcW w:w="6521" w:type="dxa"/></w:tcPr><w:p/></w:tc>
<w:tc><w:tcPr><w:tcW w:w="998" w:type="dxa"/></w:tcPr><w:p/></w:tc>
<w:tc><w:tcPr><w:tcW w:w="703" w:type="dxa"/></w:tcPr><w:p><w:pPr><w:jc w:val="center"/></w:pPr><w:r><w:rPr><w:sz w:val="18"/></w:rPr><w:t>%s</w:t></w:r></w:p></w:tc>
<w:tc><w:tcPr><w:tcW w:w="5245" w:type="dxa"/></w:tcPr><w:p>%s%s</w:p></w:tc>
<w:tc><w:tcPr><w:tcW w:w="1276" w:type="dxa"/></w:tcPr><w:p><w:pPr><w:jc w:val="center"/></w:pPr><w:r><w:rPr><w:sz w:val="18"/></w:rPr><w:t>%s</w:t></w:r></w:p></w:tc>
</w:tr>`, opt.Key, renderRunsWithBreaks(opt.Text), optDrawing, kunciVal))
				}
			}
		}
	}

	// 2. Siapkan baris XML Tabel 2 (Soal Uraian / Esai - JENIS = 2)
	var tbl2RowsXML strings.Builder
	tbl2RowsXML.WriteString(`<w:tr><w:trPr><w:tblHeader/></w:trPr>
<w:tc><w:tcPr><w:tcW w:w="600" w:type="dxa"/><w:shd w:val="clear" w:color="auto" w:fill="E2E8F0"/></w:tcPr><w:p><w:pPr><w:jc w:val="center"/></w:pPr><w:r><w:rPr><w:b/><w:sz w:val="18"/></w:rPr><w:t>NO</w:t></w:r></w:p></w:tc>
<w:tc><w:tcPr><w:tcW w:w="6480" w:type="dxa"/><w:shd w:val="clear" w:color="auto" w:fill="E2E8F0"/></w:tcPr><w:p><w:pPr><w:jc w:val="center"/></w:pPr><w:r><w:rPr><w:b/><w:sz w:val="18"/></w:rPr><w:t>SOAL</w:t></w:r></w:p></w:tc>
<w:tc><w:tcPr><w:tcW w:w="900" w:type="dxa"/><w:shd w:val="clear" w:color="auto" w:fill="E2E8F0"/></w:tcPr><w:p><w:pPr><w:jc w:val="center"/></w:pPr><w:r><w:rPr><w:b/><w:sz w:val="18"/></w:rPr><w:t>JENIS</w:t></w:r></w:p></w:tc>
<w:tc><w:tcPr><w:tcW w:w="7321" w:type="dxa"/><w:shd w:val="clear" w:color="auto" w:fill="E2E8F0"/></w:tcPr><w:p><w:pPr><w:jc w:val="center"/></w:pPr><w:r><w:rPr><w:b/><w:sz w:val="18"/></w:rPr><w:t>JAWABAN</w:t></w:r></w:p></w:tc>
</w:tr>`)

	if len(essayQuestions) == 0 {
		// Baris kosong jika bank soal belum memiliki Esai
		tbl2RowsXML.WriteString(`<w:tr>
<w:tc><w:tcPr><w:tcW w:w="600" w:type="dxa"/></w:tcPr><w:p><w:pPr><w:jc w:val="center"/></w:pPr><w:r><w:rPr><w:sz w:val="18"/></w:rPr><w:t>1</w:t></w:r></w:p></w:tc>
<w:tc><w:tcPr><w:tcW w:w="6480" w:type="dxa"/></w:tcPr><w:p/></w:tc>
<w:tc><w:tcPr><w:tcW w:w="900" w:type="dxa"/></w:tcPr><w:p><w:pPr><w:jc w:val="center"/></w:pPr><w:r><w:rPr><w:sz w:val="18"/></w:rPr><w:t>2</w:t></w:r></w:p></w:tc>
<w:tc><w:tcPr><w:tcW w:w="7321" w:type="dxa"/></w:tcPr><w:p/></w:tc>
</w:tr>`)
	} else {
		for qIdx, q := range essayQuestions {
			qNum := qIdx + 1
			var promptDrawing string
			if q.MediaType == "image" && q.MediaURL != nil && *q.MediaURL != "" {
				rId := registerImage(*q.MediaURL)
				promptDrawing = renderDrawingXML(rId)
			}

			expText := ""
			if q.Explanation != nil {
				expText = *q.Explanation
			}

			tbl2RowsXML.WriteString(fmt.Sprintf(`<w:tr>
<w:tc><w:tcPr><w:tcW w:w="600" w:type="dxa"/></w:tcPr><w:p><w:pPr><w:jc w:val="center"/></w:pPr><w:r><w:rPr><w:sz w:val="18"/></w:rPr><w:t>%d</w:t></w:r></w:p></w:tc>
<w:tc><w:tcPr><w:tcW w:w="6480" w:type="dxa"/></w:tcPr><w:p>%s%s</w:p></w:tc>
<w:tc><w:tcPr><w:tcW w:w="900" w:type="dxa"/></w:tcPr><w:p><w:pPr><w:jc w:val="center"/></w:pPr><w:r><w:rPr><w:sz w:val="18"/></w:rPr><w:t>2</w:t></w:r></w:p></w:tc>
<w:tc><w:tcPr><w:tcW w:w="7321" w:type="dxa"/></w:tcPr><w:p>%s</w:p></w:tc>
</w:tr>`, qNum, renderRunsWithBreaks(q.Prompt), promptDrawing, renderRunsWithBreaks(expText)))
		}
	}

	t1Header := `<w:tbl><w:tblPr><w:tblW w:w="15302" w:type="dxa"/><w:tblBorders><w:top w:val="single" w:sz="6" w:space="0" w:color="000000"/><w:left w:val="single" w:sz="6" w:space="0" w:color="000000"/><w:bottom w:val="single" w:sz="6" w:space="0" w:color="000000"/><w:right w:val="single" w:sz="6" w:space="0" w:color="000000"/><w:insideH w:val="single" w:sz="4" w:space="0" w:color="000000"/><w:insideV w:val="single" w:sz="4" w:space="0" w:color="000000"/></w:tblBorders><w:tblCellMar><w:top w:w="15" w:type="dxa"/><w:left w:w="15" w:type="dxa"/><w:bottom w:w="15" w:type="dxa"/><w:right w:w="15" w:type="dxa"/></w:tblCellMar><w:tblLook w:val="04A0" w:firstRow="1" w:lastRow="0" w:firstColumn="1" w:lastColumn="0" w:noHBand="0" w:noVBand="1"/></w:tblPr><w:tblGrid><w:gridCol w:w="559"/><w:gridCol w:w="6521"/><w:gridCol w:w="998"/><w:gridCol w:w="703"/><w:gridCol w:w="5245"/><w:gridCol w:w="1276"/></w:tblGrid>`

	t2Header := `<w:tbl><w:tblPr><w:tblW w:w="0" w:type="auto"/><w:tblBorders><w:top w:val="single" w:sz="6" w:space="0" w:color="000000"/><w:left w:val="single" w:sz="6" w:space="0" w:color="000000"/><w:bottom w:val="single" w:sz="6" w:space="0" w:color="000000"/><w:right w:val="single" w:sz="6" w:space="0" w:color="000000"/><w:insideH w:val="single" w:sz="4" w:space="0" w:color="000000"/><w:insideV w:val="single" w:sz="4" w:space="0" w:color="000000"/></w:tblBorders><w:tblCellMar><w:top w:w="15" w:type="dxa"/><w:left w:w="15" w:type="dxa"/><w:bottom w:w="15" w:type="dxa"/><w:right w:w="15" w:type="dxa"/></w:tblCellMar><w:tblLook w:val="04A0" w:firstRow="1" w:lastRow="0" w:firstColumn="1" w:lastColumn="0" w:noHBand="0" w:noVBand="1"/></w:tblPr><w:tblGrid><w:gridCol w:w="600"/><w:gridCol w:w="6480"/><w:gridCol w:w="900"/><w:gridCol w:w="7321"/></w:tblGrid>`

	newTbl1 := fmt.Sprintf("%s%s</w:tbl>", t1Header, tbl1RowsXML.String())
	newTbl2 := fmt.Sprintf("%s%s</w:tbl>", t2Header, tbl2RowsXML.String())

	// Cari batas tabel top-level di document.xml secara deterministik dengan depth-tracking
	origDocXML := string(allFiles["word/document.xml"])
	tblTagRegex := regexp.MustCompile(`<(?:[a-zA-Z0-9_]+:)?tbl\b[^>]*>|</(?:[a-zA-Z0-9_]+:)?tbl>`)
	tokens := tblTagRegex.FindAllStringIndex(origDocXML, -1)

	type tblSpan struct {
		start int
		end   int
	}
	var topTables []tblSpan
	depth := 0
	curStart := -1

	for _, tok := range tokens {
		matchedStr := origDocXML[tok[0]:tok[1]]
		if !strings.HasPrefix(matchedStr, "</") {
			if depth == 0 {
				curStart = tok[0]
			}
			depth++
		} else {
			depth--
			if depth == 0 && curStart != -1 {
				topTables = append(topTables, tblSpan{start: curStart, end: tok[1]})
				curStart = -1
			}
		}
	}

	var newDocXML string
	if len(topTables) >= 2 {
		t1 := topTables[0]
		t2 := topTables[1]
		newDocXML = origDocXML[:t1.start] + newTbl1 + origDocXML[t1.end:t2.start] + newTbl2 + origDocXML[t2.end:]
	} else if len(topTables) == 1 {
		t1 := topTables[0]
		newDocXML = origDocXML[:t1.start] + newTbl1 + origDocXML[t1.end:]
	} else {
		newDocXML = origDocXML
	}

	allFiles["word/document.xml"] = []byte(newDocXML)

	// Perbarui word/_rels/document.xml.rels jika ada media baru yang ditambahkan
	if len(mediaRelMap) > 0 {
		origRelsXML := string(allFiles["word/_rels/document.xml.rels"])
		var relsAppend strings.Builder
		for url, rId := range mediaRelMap {
			imgFilename := ""
			for path := range addedMediaFiles {
				if strings.Contains(path, rId) {
					imgFilename = filepath.Base(path)
					break
				}
			}
			if imgFilename == "" {
				imgFilename = filepath.Base(url)
			}
			relsAppend.WriteString(fmt.Sprintf(`<Relationship Id="%s" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/image" Target="media/%s"/>`, rId, imgFilename))
		}
		if strings.Contains(origRelsXML, "</Relationships>") {
			relsAppend.WriteString("</Relationships>")
			newRelsXML := strings.Replace(origRelsXML, "</Relationships>", relsAppend.String(), 1)
			allFiles["word/_rels/document.xml.rels"] = []byte(newRelsXML)
		} else if strings.Contains(origRelsXML, "</ns0:Relationships>") {
			relsAppend.WriteString("</ns0:Relationships>")
			newRelsXML := strings.Replace(origRelsXML, "</ns0:Relationships>", relsAppend.String(), 1)
			allFiles["word/_rels/document.xml.rels"] = []byte(newRelsXML)
		}
	}

	// Masukkan seluruh berkas media gambar ke dalam arsip zip
	for mediaPath, mediaData := range addedMediaFiles {
		allFiles[mediaPath] = mediaData
	}

	// Pastikan [Content_Types].xml memuat ekstensi gambar yang ditambahkan
	if len(addedMediaFiles) > 0 {
		ctXML := string(allFiles["[Content_Types].xml"])
		var ctAppend strings.Builder
		if !strings.Contains(ctXML, `Extension="jpg"`) && !strings.Contains(ctXML, `Extension="JPG"`) {
			ctAppend.WriteString(`<Default Extension="jpg" ContentType="image/jpeg"/>`)
		}
		if !strings.Contains(ctXML, `Extension="png"`) && !strings.Contains(ctXML, `Extension="PNG"`) {
			ctAppend.WriteString(`<Default Extension="png" ContentType="image/png"/>`)
		}
		if !strings.Contains(ctXML, `Extension="jpeg"`) && !strings.Contains(ctXML, `Extension="JPEG"`) {
			ctAppend.WriteString(`<Default Extension="jpeg" ContentType="image/jpeg"/>`)
		}
		if ctAppend.Len() > 0 {
			ctAppend.WriteString("</Types>")
			ctXML = strings.Replace(ctXML, "</Types>", ctAppend.String(), 1)
			allFiles["[Content_Types].xml"] = []byte(ctXML)
		}
	}

	// Tulis zip keluaran
	var outBuf bytes.Buffer
	zw := zip.NewWriter(&outBuf)
	for fname, data := range allFiles {
		fh := &zip.FileHeader{
			Name:   fname,
			Method: zip.Deflate,
		}
		w, err := zw.CreateHeader(fh)
		if err != nil {
			return nil, "", fmt.Errorf("gagal membuat entri berkas zip: %w", err)
		}
		if _, err := w.Write(data); err != nil {
			return nil, "", fmt.Errorf("gagal menulis data zip: %w", err)
		}
	}

	if err := zw.Close(); err != nil {
		return nil, "", fmt.Errorf("gagal menutup arsip zip docx: %w", err)
	}

	safeTitle := sanitizeFilename(detail.Title)
	filename := fmt.Sprintf("bank_soal_%s.docx", safeTitle)
	return outBuf.Bytes(), filename, nil
}
