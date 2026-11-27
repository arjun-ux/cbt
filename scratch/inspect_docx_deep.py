import zipfile
import xml.etree.ElementTree as ET

docx_path = r"D:\6. PORTOFOLIO CODING\1. On Progress\6. Lms\Soal IPA IX.docx"

with zipfile.ZipFile(docx_path, 'r') as z:
    doc_xml = z.read('word/document.xml')
    root = ET.fromstring(doc_xml)
    ns = {
        'w': 'http://schemas.openxmlformats.org/wordprocessingml/2006/main',
        'r': 'http://schemas.openxmlformats.org/officeDocument/2006/relationships',
        'm': 'http://schemas.openxmlformats.org/officeDocument/2006/math',
        'a': 'http://schemas.openxmlformats.org/drawingml/2006/main',
        'pic': 'http://schemas.openxmlformats.org/drawingml/2006/picture',
        'v': 'urn:schemas-microsoft-com:vml'
    }
    
    # 1. Print all paragraphs in document to understand the guidelines/instructions
    print("=== ALL PARAGRAPHS ===")
    for p in root.findall('.//w:p', ns):
        text = "".join([t.text for t in p.findall('.//w:t', ns) if t.text]).strip()
        # only print if parent is body (not in table cell)
        # we can check if it has tbl ancestor
        parent = p
        is_in_cell = False
        # simple check: if text is interesting
        if text.startswith("I.") or text.startswith("II.") or text.startswith("III.") or text.startswith("IV.") or text.startswith("V.") or "JENIS" in text or "Petunjuk" in text or "KUNCI" in text:
            print(f"HEADER/NOTE: {text}")

    # 2. Inspect Table 1 (Pilihan Ganda) in detail
    tables = root.findall('.//w:tbl', ns)
    t1 = tables[0]
    rows1 = t1.findall('.//w:tr', ns)
    print(f"\n=== TABLE 1 HEADER & FIRST 2 QUESTIONS ===")
    for r_idx in range(min(18, len(rows1))):
        row = rows1[r_idx]
        cells = row.findall('.//w:tc', ns)
        c_texts = []
        has_drawings = False
        for cell in cells:
            t = " ".join([node.text for node in cell.findall('.//w:t', ns) if node.text]).strip()
            drawings = cell.findall('.//w:drawing', ns) + cell.findall('.//v:shape', ns)
            if drawings:
                t += f" [HAS_DRAWING: {len(drawings)}]"
            c_texts.append(t)
        print(f"Row {r_idx+1}: {c_texts}")

    # 3. Inspect Table 2 (Esai or other types)
    if len(tables) > 1:
        t2 = tables[1]
        rows2 = t2.findall('.//w:tr', ns)
        print(f"\n=== TABLE 2 (ROWS: {len(rows2)}) ===")
        for r_idx in range(min(10, len(rows2))):
            row = rows2[r_idx]
            cells = row.findall('.//w:tc', ns)
            c_texts = []
            for cell in cells:
                t = " ".join([node.text for node in cell.findall('.//w:t', ns) if node.text]).strip()
                drawings = cell.findall('.//w:drawing', ns) + cell.findall('.//v:shape', ns)
                if drawings:
                    t += f" [HAS_DRAWING: {len(drawings)}]"
                c_texts.append(t)
            print(f"Row {r_idx+1}: {c_texts}")
            
    # Relationships for images
    rels_xml = z.read('word/_rels/document.xml.rels')
    rels_root = ET.fromstring(rels_xml)
    print("\n=== RELATIONSHIPS FOR MEDIA ===")
    for rel in rels_root:
        if 'image' in rel.attrib.get('Type', ''):
            print(f"Rel ID: {rel.attrib.get('Id')} -> Target: {rel.attrib.get('Target')}")
