import zipfile
import xml.etree.ElementTree as ET
import os

docx_path = r"D:\6. PORTOFOLIO CODING\1. On Progress\6. Lms\Soal IPA IX.docx"

with zipfile.ZipFile(docx_path, 'r') as z:
    file_list = z.namelist()
    print("=== FILES IN DOCX ===")
    media_files = [f for f in file_list if f.startswith('word/media/')]
    print(f"Total files: {len(file_list)}")
    print(f"Media files count: {len(media_files)}")
    for mf in media_files[:10]:
        print(f"  Media: {mf}")
    if len(media_files) > 10:
        print(f"  ... and {len(media_files) - 10} more media files")
    
    # Parse word/document.xml
    doc_xml = z.read('word/document.xml')
    root = ET.fromstring(doc_xml)
    
    # Namespaces
    ns = {
        'w': 'http://schemas.openxmlformats.org/wordprocessingml/2006/main',
        'r': 'http://schemas.openxmlformats.org/officeDocument/2006/relationships',
        'm': 'http://schemas.openxmlformats.org/officeDocument/2006/math',
        'a': 'http://schemas.openxmlformats.org/drawingml/2006/main',
        'pic': 'http://schemas.openxmlformats.org/drawingml/2006/picture'
    }
    
    # Check tables
    tables = root.findall('.//w:tbl', ns)
    print(f"\n=== TABLES COUNT: {len(tables)} ===")
    
    for t_idx, tbl in enumerate(tables):
        rows = tbl.findall('.//w:tr', ns)
        print(f"\n--- Table {t_idx + 1}: {len(rows)} rows ---")
        # Print first 5 rows and last 2 rows
        sample_rows = list(enumerate(rows))
        to_print = sample_rows[:6]
        if len(sample_rows) > 8:
            to_print.append((len(sample_rows)-1, rows[-1]))
            
        for r_idx, row in to_print:
            cells = row.findall('.//w:tc', ns)
            cell_texts = []
            for cell in cells:
                # get all w:t in cell
                texts = [node.text for node in cell.findall('.//w:t', ns) if node.text]
                cell_texts.append(" ".join(texts).strip())
            print(f"  Row {r_idx + 1} ({len(cells)} cols): {cell_texts[:6]}")
            
    # Check if there is text outside tables
    body = root.find('w:body', ns)
    if body is not None:
        paragraphs = body.findall('w:p', ns)
        print(f"\n=== DIRECT PARAGRAPHS IN BODY: {len(paragraphs)} ===")
        for p in paragraphs[:10]:
            p_text = "".join([node.text for node in p.findall('.//w:t', ns) if node.text]).strip()
            if p_text:
                print(f"  P: {p_text}")
