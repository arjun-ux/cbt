import zipfile
import xml.etree.ElementTree as ET
import copy

source_docx = "Soal IPA IX.docx"
target_docx = "backend/templates/template_soal_lms.docx"

with zipfile.ZipFile(source_docx, 'r') as z:
    all_files = {}
    for name in z.namelist():
        # exclude unused images
        if not name.startswith("word/media/"):
            all_files[name] = z.read(name)

doc_xml = all_files["word/document.xml"]
rels_xml = all_files["word/_rels/document.xml.rels"]

# Clean rels_xml: remove image relationships
rels_root = ET.fromstring(rels_xml)
cleaned_rels = [elem for elem in rels_root if not ('image' in elem.attrib.get('Target', '') or 'media' in elem.attrib.get('Target', ''))]
new_rels_root = ET.Element(rels_root.tag, rels_root.attrib)
for elem in cleaned_rels:
    new_rels_root.append(elem)
all_files["word/_rels/document.xml.rels"] = ET.tostring(new_rels_root, encoding='utf-8', xml_declaration=True)

# Parse document.xml
root = ET.fromstring(doc_xml)
ns = {'w': 'http://schemas.openxmlformats.org/wordprocessingml/2006/main'}
body = root.find('w:body', ns)
tables = body.findall('w:tbl', ns)
tbl1 = tables[0]
tbl2 = tables[1]

# In tbl1, we have 251 rows.
# row 0: header
# rows 1-5: question 1 (sample)
# rows 6-250: questions 2-50
# Let's clean questions 1 to 50:
rows1 = tbl1.findall('w:tr', ns)
# row 151:156 was row 31 (clean template row)
clean_template_rows = [copy.deepcopy(r) for r in rows1[151:156]]

# Function to set text in a cell
def set_cell_text(cell, text):
    # remove existing drawings / text
    p = cell.find('.//w:p', ns)
    if p is None:
        p = ET.SubElement(cell, '{http://schemas.openxmlformats.org/wordprocessingml/2006/main}p')
    # clear p children except pPr
    pPr = p.find('w:pPr', ns)
    p.clear()
    if pPr is not None:
        p.append(pPr)
    if text:
        r = ET.SubElement(p, '{http://schemas.openxmlformats.org/wordprocessingml/2006/main}r')
        t = ET.SubElement(r, '{http://schemas.openxmlformats.org/wordprocessingml/2006/main}t')
        t.text = text

# Build new rows for tbl1
new_tbl1_rows = [rows1[0]] # header

# Question 1: sample question
q1_rows = [copy.deepcopy(r) for r in clean_template_rows]
cells_q1_0 = [c for c in q1_rows[0] if c.tag.endswith('tc')]
set_cell_text(cells_q1_0[0], "1")
set_cell_text(cells_q1_0[1], "Berikut ini yang merupakan satuan internasional (SI) untuk besaran panjang adalah ...")
set_cell_text(cells_q1_0[2], "1")
set_cell_text(cells_q1_0[3], "A")
set_cell_text(cells_q1_0[4], "Meter")
set_cell_text(cells_q1_0[5], "v")

cells_q1_1 = [c for c in q1_rows[1] if c.tag.endswith('tc')]
set_cell_text(cells_q1_1[3], "B")
set_cell_text(cells_q1_1[4], "Centimeter")

cells_q1_2 = [c for c in q1_rows[2] if c.tag.endswith('tc')]
set_cell_text(cells_q1_2[3], "C")
set_cell_text(cells_q1_2[4], "Kilometer")

cells_q1_3 = [c for c in q1_rows[3] if c.tag.endswith('tc')]
set_cell_text(cells_q1_3[3], "D")
set_cell_text(cells_q1_3[4], "Milimeter")

cells_q1_4 = [c for c in q1_rows[4] if c.tag.endswith('tc')]
set_cell_text(cells_q1_4[3], "E")
set_cell_text(cells_q1_4[4], "")

new_tbl1_rows.extend(q1_rows)

# Questions 2 to 50: clean blank rows
for q_num in range(2, 51):
    q_rows = [copy.deepcopy(r) for r in clean_template_rows]
    c0 = [c for c in q_rows[0] if c.tag.endswith('tc')]
    set_cell_text(c0[0], str(q_num))
    set_cell_text(c0[1], "")
    set_cell_text(c0[2], "1")
    set_cell_text(c0[3], "A")
    set_cell_text(c0[4], "")
    set_cell_text(c0[5], "")

    c1 = [c for c in q_rows[1] if c.tag.endswith('tc')]
    set_cell_text(c1[3], "B")
    set_cell_text(c1[4], "")
    set_cell_text(c1[5], "")

    c2 = [c for c in q_rows[2] if c.tag.endswith('tc')]
    set_cell_text(c2[3], "C")
    set_cell_text(c2[4], "")
    set_cell_text(c2[5], "")

    c3 = [c for c in q_rows[3] if c.tag.endswith('tc')]
    set_cell_text(c3[3], "D")
    set_cell_text(c3[4], "")
    set_cell_text(c3[5], "")

    c4 = [c for c in q_rows[4] if c.tag.endswith('tc')]
    set_cell_text(c4[3], "E")
    set_cell_text(c4[4], "")
    set_cell_text(c4[5], "")

    new_tbl1_rows.extend(q_rows)

# Replace rows in tbl1
for r in rows1:
    tbl1.remove(r)
for r in new_tbl1_rows:
    tbl1.append(r)

# In tbl2 (Uraian): 11 rows.
# row 0: header
# row 1: sample question 1
# rows 2-10: blank questions 2-10
rows2 = tbl2.findall('w:tr', ns)
clean_template_r2 = copy.deepcopy(rows2[6]) # row 6 has JENIS = 2

new_tbl2_rows = [rows2[0]] # header

# Question 1: sample essay
q2_row1 = copy.deepcopy(clean_template_r2)
cells_e1 = [c for c in q2_row1 if c.tag.endswith('tc')]
set_cell_text(cells_e1[0], "1")
set_cell_text(cells_e1[1], "Jelaskan perbedaan antara besaran pokok dan besaran turunan, serta berikan masing-masing 2 contoh!")
set_cell_text(cells_e1[2], "2")
set_cell_text(cells_e1[3], "Besaran pokok adalah besaran yang satuannya telah didefinisikan secara internasional (contoh: panjang, massa). Besaran turunan adalah besaran yang diturunkan dari besaran pokok (contoh: kecepatan, luas).")
new_tbl2_rows.append(q2_row1)

for q_num in range(2, 11):
    q2_row = copy.deepcopy(clean_template_r2)
    c_e = [c for c in q2_row if c.tag.endswith('tc')]
    set_cell_text(c_e[0], str(q_num))
    set_cell_text(c_e[1], "")
    set_cell_text(c_e[2], "2")
    set_cell_text(c_e[3], "")
    new_tbl2_rows.append(q2_row)

for r in rows2:
    tbl2.remove(r)
for r in new_tbl2_rows:
    tbl2.append(r)

all_files["word/document.xml"] = ET.tostring(root, encoding='utf-8', xml_declaration=True)

# Write to target_docx
with zipfile.ZipFile(target_docx, 'w', compression=zipfile.ZIP_DEFLATED) as z_out:
    for name, content in all_files.items():
        z_out.writestr(name, content)

print(f"Clean template successfully created at: {target_docx}")
