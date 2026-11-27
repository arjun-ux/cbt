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

func extractCellTextAndImagesWithTables(cellXML []byte, relMap map[string]string) (string, []string) {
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
				// Format tableRows as Markdown table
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
	return fullText, images
}

func main() {
	f, err := os.Open("Soal IPA IX.docx")
	if err != nil {
		fmt.Printf("Open error: %v\n", err)
		return
	}
	defer f.Close()

	fi, _ := f.Stat()
	zr, _ := zip.NewReader(f, fi.Size())

	relMap := make(map[string]string)
	for _, zf := range zr.File {
		if zf.Name == "word/_rels/document.xml.rels" {
			rc, _ := zf.Open()
			data, _ := io.ReadAll(rc)
			rc.Close()
			var rels RelsDocument
			xml.Unmarshal(data, &rels)
			for _, r := range rels.Relationships {
				relMap[r.ID] = r.Target
			}
			break
		}
	}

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
	xml.Unmarshal(docXML, &doc)

	// Table 2 (Esai)
	tbl2 := doc.Body.Tables[1]
	row2 := tbl2.Rows[1] // First essay question
	cell1 := row2.Cells[1]

	prompt, imgs := extractCellTextAndImagesWithTables(cell1.InnerXML, relMap)
	fmt.Printf("EXTRACTED ESSAY #1 PROMPT:\n%s\n\nIMAGES: %v\n", prompt, imgs)
}
