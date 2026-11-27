package main

import (
	"archive/zip"
	"encoding/xml"
	"fmt"
	"io"
	"os"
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

func main() {
	f, err := os.Open("Soal MTK US-7.docx")
	if err != nil {
		fmt.Printf("Error opening file: %v\n", err)
		return
	}
	defer f.Close()

	fi, _ := f.Stat()
	zr, err := zip.NewReader(f, fi.Size())
	if err != nil {
		fmt.Printf("Zip error: %v\n", err)
		return
	}

	fmt.Println("=== ZIP ENTRIES IN Soal MTK US-7.docx ===")
	var docXML []byte
	var mediaFiles []string
	for _, zf := range zr.File {
		if strings.HasPrefix(zf.Name, "word/media/") {
			mediaFiles = append(mediaFiles, zf.Name)
		}
		if zf.Name == "word/document.xml" {
			rc, _ := zf.Open()
			docXML, _ = io.ReadAll(rc)
			rc.Close()
		}
	}
	fmt.Printf("Total files in zip: %d\n", len(zr.File))
	fmt.Printf("Media files (%d): %v\n", len(mediaFiles), mediaFiles)

	if len(docXML) == 0 {
		fmt.Println("word/document.xml not found")
		return
	}

	var doc WDocument
	if err := xml.Unmarshal(docXML, &doc); err != nil {
		fmt.Printf("Unmarshal doc error: %v\n", err)
		return
	}

	fmt.Printf("\n=== BODY TABLES COUNT: %d ===\n", len(doc.Body.Tables))
	for tIdx, tbl := range doc.Body.Tables {
		fmt.Printf("Table %d: Rows count = %d\n", tIdx+1, len(tbl.Rows))
		for rIdx := 0; rIdx < len(tbl.Rows) && rIdx < 5; rIdx++ {
			row := tbl.Rows[rIdx]
			fmt.Printf("  Row %d has %d cells\n", rIdx, len(row.Cells))
		}
	}

	// Check for math tags in document.xml (m:oMath, m:f, m:sSup, etc.)
	xmlStr := string(docXML)
	hasOMath := strings.Contains(xmlStr, "oMath") || strings.Contains(xmlStr, "<m:")
	fmt.Printf("\nContains OMML/Equation tags (<m:...>): %v\n", hasOMath)
	if hasOMath {
		// find samples of m: tags
		sampleIdx := strings.Index(xmlStr, "<m:")
		if sampleIdx != -1 {
			endIdx := sampleIdx + 500
			if endIdx > len(xmlStr) {
				endIdx = len(xmlStr)
			}
			fmt.Printf("Sample math tag snippet: %s\n", xmlStr[sampleIdx:endIdx])
		}
	}
}
