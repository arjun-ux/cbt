import zipfile
import xml.etree.ElementTree as ET

docx_path = r"D:\6. PORTOFOLIO CODING\1. On Progress\6. Lms\Soal IPA IX.docx"
output_path = r"D:\6. PORTOFOLIO CODING\1. On Progress\6. Lms\scratch\docx_analysis.txt"

with open(output_path, "w", encoding="utf-8") as out:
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
        
        # Relationships mapping
        rels_xml = z.read('word/_rels/document.xml.rels')
        rels_root = ET.fromstring(rels_xml)
        rel_map = {}
        for rel in rels_root:
            rel_map[rel.attrib.get('Id')] = rel.attrib.get('Target')
            
        out.write("=== RELATIONSHIPS FOR MEDIA ===\n")
        for r_id, target in rel_map.items():
            if 'image' in target or 'media' in target:
                out.write(f"Rel: {r_id} -> {target}\n")
                
        # Instructions / Paragraphs outside tables
        out.write("\n=== INSTRUCTIONS / HEADER PARAGRAPHS ===\n")
        body = root.find('w:body', ns)
        if body is not None:
            for p in body.findall('w:p', ns):
                t = "".join([node.text for node in p.findall('.//w:t', ns) if node.text]).strip()
                if t:
                    out.write(f"[P] {t}\n")

        # Tables analysis
        tables = root.findall('.//w:tbl', ns)
        out.write(f"\n=== TOTAL TABLES: {len(tables)} ===\n")
        for t_idx, tbl in enumerate(tables):
            rows = tbl.findall('.//w:tr', ns)
            out.write(f"\n=========================================\n")
            out.write(f"TABLE {t_idx + 1} ({len(rows)} rows)\n")
            out.write(f"=========================================\n")
            for r_idx, row in enumerate(rows):
                cells = row.findall('.//w:tc', ns)
                c_texts = []
                for c_idx, cell in enumerate(cells):
                    # check text
                    t = " ".join([node.text for node in cell.findall('.//w:t', ns) if node.text]).strip()
                    # check drawings
                    drawings = cell.findall('.//w:drawing', ns)
                    vml_shapes = cell.findall('.//v:shape', ns)
                    img_refs = []
                    for d in drawings:
                        blips = d.findall('.//a:blip', ns)
                        for b in blips:
                            embed_id = b.attrib.get('{http://schemas.openxmlformats.org/officeDocument/2006/relationships}embed')
                            if embed_id and embed_id in rel_map:
                                img_refs.append(rel_map[embed_id])
                    for v in vml_shapes:
                        imagedatas = v.findall('.//v:imagedata', ns)
                        for im in imagedatas:
                            embed_id = im.attrib.get('{http://schemas.openxmlformats.org/officeDocument/2006/relationships}id')
                            if embed_id and embed_id in rel_map:
                                img_refs.append(rel_map[embed_id])
                    if img_refs:
                        t += f" [IMAGES: {', '.join(img_refs)}]"
                    c_texts.append(t)
                out.write(f"Row {r_idx + 1} [{len(cells)} cols]: {c_texts}\n")

print("Analysis written to scratch/docx_analysis.txt")
