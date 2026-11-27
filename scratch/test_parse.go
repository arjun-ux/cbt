package main

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
)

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

func extractCellTextAndImages(cellXML []byte, relMap map[string]string) (string, []string) {
	decoder := xml.NewDecoder(bytes.NewReader(cellXML))
	var textParts []string
	var images []string
	inParagraph := false
	var currentP []string

	for {
		token, err := decoder.Token()
		if err != nil {
			break
		}

		switch elem := token.(type) {
		case xml.StartElement:
			local := elem.Name.Local
			if local == "p" {
				inParagraph = true
				currentP = nil
			} else if local == "t" {
				// Read text inside <w:t>
				var t string
				if err := decoder.DecodeElement(&t, &elem); err == nil && t != "" {
					currentP = append(currentP, t)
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
			}
		case xml.EndElement:
			if elem.Name.Local == "p" && inParagraph {
				if len(currentP) > 0 {
					pText := strings.TrimSpace(strings.Join(currentP, ""))
					if pText != "" {
						textParts = append(textParts, pText)
					}
				}
				inParagraph = false
			}
		}
	}

	fullText := strings.Join(textParts, "\n")
	// Clean redundant spaces but keep newlines
	fullText = cleanText(fullText)
	return fullText, images
}

func cleanText(s string) string {
	lines := strings.Split(s, "\n")
	var cleanedLines []string
	spaceRegex := regexp.MustCompile(`[ \t]+`)
	for _, l := range lines {
		trimmed := spaceRegex.ReplaceAllString(strings.TrimSpace(l), " ")
		if trimmed != "" {
			cleanedLines = append(cleanedLines, trimmed)
		}
	}
	return strings.Join(cleanedLines, "\n")
}

func main() {
	filePath := "Soal IPA IX.docx"
	f, err := os.Open(filePath)
	if err != nil {
		fmt.Printf("Error opening file: %v\n", err)
		return
	}
	defer f.Close()

	fi, err := f.Stat()
	if err != nil {
		fmt.Printf("Stat error: %v\n", err)
		return
	}

	zr, err := zip.NewReader(f, fi.Size())
	if err != nil {
		fmt.Printf("Zip error: %v\n", err)
		return
	}

	relMap := make(map[string]string)
	for _, zf := range zr.File {
		if zf.Name == "word/_rels/document.xml.rels" {
			rc, err := zf.Open()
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
		}
	}

	fmt.Printf("Loaded %d relationships\n", len(relMap))

	var docXML []byte
	for _, zf := range zr.File {
		if zf.Name == "word/document.xml" {
			rc, _ := zf.Open()
			docXML, _ = io.ReadAll(rc)
			rc.Close()
			break
		}
	}

	var doc WDocument
	if err := xml.Unmarshal(docXML, &doc); err != nil {
		fmt.Printf("XML Unmarshal error: %v\n", err)
		return
	}

	fmt.Printf("Found %d top-level tables in document.xml\n", len(doc.Body.Tables))

	// Table 1: PG
	if len(doc.Body.Tables) > 0 {
		tbl := doc.Body.Tables[0]
		fmt.Printf("Table 1 has %d rows\n", len(tbl.Rows))
		pgQuestionsCount := 0
		for rIdx, row := range tbl.Rows {
			if rIdx == 0 {
				continue // header
			}
			if len(row.Cells) < 6 {
				continue
			}
			noText, _ := extractCellTextAndImages(row.Cells[0].InnerXML, relMap)
			soalText, soalImages := extractCellTextAndImages(row.Cells[1].InnerXML, relMap)
			jenisText, _ := extractCellTextAndImages(row.Cells[2].InnerXML, relMap)
			opsiText, _ := extractCellTextAndImages(row.Cells[3].InnerXML, relMap)
			jawabanText, _ := extractCellTextAndImages(row.Cells[4].InnerXML, relMap)
			kunciText, _ := extractCellTextAndImages(row.Cells[5].InnerXML, relMap)

			if strings.TrimSpace(noText) != "" && strings.TrimSpace(soalText) != "" {
				pgQuestionsCount++
				if pgQuestionsCount <= 3 {
					fmt.Printf("[PG #%d] No: %s | Jenis: %s | Opsi: %s | Kunci: %s | Img: %v\n  Soal: %s\n  Jwb A: %s\n",
						pgQuestionsCount, noText, jenisText, opsiText, kunciText, soalImages,
						truncate(soalText, 60), truncate(jawabanText, 40))
				}
			}
		}
		fmt.Printf("Total PG Questions with Prompt: %d\n", pgQuestionsCount)
	}

	// Table 2: Esai
	if len(doc.Body.Tables) > 1 {
		tbl := doc.Body.Tables[1]
		fmt.Printf("Table 2 has %d rows\n", len(tbl.Rows))
		essayCount := 0
		for rIdx, row := range tbl.Rows {
			if rIdx == 0 {
				continue
			}
			if len(row.Cells) < 4 {
				continue
			}
			noText, _ := extractCellTextAndImages(row.Cells[0].InnerXML, relMap)
			soalText, soalImages := extractCellTextAndImages(row.Cells[1].InnerXML, relMap)
			jenisText, _ := extractCellTextAndImages(row.Cells[2].InnerXML, relMap)
			jawabanText, _ := extractCellTextAndImages(row.Cells[3].InnerXML, relMap)

			if strings.TrimSpace(noText) != "" && strings.TrimSpace(soalText) != "" {
				essayCount++
				fmt.Printf("[Esai #%d] No: %s | Jenis: %s | Img: %v\n  Soal: %s\n  Kunci/Pembahasan: %s\n",
					essayCount, noText, jenisText, soalImages, truncate(soalText, 60), truncate(jawabanText, 50))
			}
		}
		fmt.Printf("Total Essay Questions with Prompt: %d\n", essayCount)
	}
}

func truncate(s string, max int) string {
	s = strings.ReplaceAll(s, "\n", " ")
	if len(s) > max {
		return s[:max] + "..."
	}
	return s
}
