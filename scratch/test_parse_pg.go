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

type ParsedPGQuestion struct {
	Number     string
	Prompt     string
	Images     []string
	Options    map[string]string
	OptImages  map[string]string
	CorrectKey string
}

func main() {
	f, _ := os.Open("Soal IPA IX.docx")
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

	tbl := doc.Body.Tables[0]
	var questions []ParsedPGQuestion
	var current *ParsedPGQuestion

	isCorrectKey := func(k string) bool {
		k = strings.TrimSpace(strings.ToLower(k))
		return k == "v" || k == "x" || k == "1" || k == "true" || k == "ya"
	}

	commitCurrent := func() {
		if current != nil {
			if strings.TrimSpace(current.Prompt) != "" {
				questions = append(questions, *current)
			}
			current = nil
		}
	}

	for rIdx, row := range tbl.Rows {
		if rIdx == 0 || len(row.Cells) < 6 {
			continue
		}
		noText, _ := extractCellTextAndImages(row.Cells[0].InnerXML, relMap)
		soalText, soalImages := extractCellTextAndImages(row.Cells[1].InnerXML, relMap)
		opsiText, _ := extractCellTextAndImages(row.Cells[3].InnerXML, relMap)
		jawabanText, jwbImages := extractCellTextAndImages(row.Cells[4].InnerXML, relMap)
		kunciText, _ := extractCellTextAndImages(row.Cells[5].InnerXML, relMap)

		opsiKey := strings.ToUpper(strings.TrimSpace(opsiText))
		noTrim := strings.TrimSpace(noText)

		if noTrim != "" {
			// New question started
			commitCurrent()
			current = &ParsedPGQuestion{
				Number:    noTrim,
				Prompt:    soalText,
				Images:    soalImages,
				Options:   make(map[string]string),
				OptImages: make(map[string]string),
			}
		}

		if current != nil && opsiKey != "" {
			if jawabanText != "" {
				current.Options[opsiKey] = jawabanText
			}
			if len(jwbImages) > 0 {
				current.OptImages[opsiKey] = jwbImages[0]
			}
			if isCorrectKey(kunciText) {
				current.CorrectKey = opsiKey
			}
		}
	}
	commitCurrent()

	fmt.Printf("Parsed %d PG questions successfully!\n", len(questions))
	for i, q := range questions {
		fmt.Printf("[%02d] No: %-2s | Correct: %-2s | Opts: %d | Img: %d | Prompt: %s\n",
			i+1, q.Number, q.CorrectKey, len(q.Options), len(q.Images), truncate(q.Prompt, 50))
	}
}

func truncate(s string, max int) string {
	s = strings.ReplaceAll(s, "\n", " ")
	if len(s) > max {
		return s[:max] + "..."
	}
	return s
}
