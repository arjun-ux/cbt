import zipfile
import io
import re

def clean_docx(path):
    with zipfile.ZipFile(path, 'r') as z:
        entries = {}
        for name in z.namelist():
            data = z.read(name)
            if name == 'word/document.xml':
                text = data.decode('utf-8')
                text = re.sub(r'\bns0:', 'w:', text)
                text = re.sub(r'\bxmlns:ns0=', 'xmlns:w=', text)
                text = re.sub(r'\bns1:', 'mc:', text)
                text = re.sub(r'\bxmlns:ns1=', 'xmlns:mc=', text)
                text = re.sub(r'\bns2:', 'w14:', text)
                text = re.sub(r'\bxmlns:ns2=', 'xmlns:w14=', text)
                text = re.sub(r'\bns3:', 'wp:', text)
                text = re.sub(r'\bxmlns:ns3=', 'xmlns:wp=', text)
                text = re.sub(r'\bns4:', 'wp14:', text)
                text = re.sub(r'\bxmlns:ns4=', 'xmlns:wp14=', text)
                text = re.sub(r'\bns5:', 'a:', text)
                text = re.sub(r'\bxmlns:ns5=', 'xmlns:a=', text)
                text = re.sub(r'\bns6:', 'r:', text)
                text = re.sub(r'\bxmlns:ns6=', 'xmlns:r=', text)
                text = re.sub(r'\bns7:', 'pic:', text)
                text = re.sub(r'\bxmlns:ns7=', 'xmlns:pic=', text)
                if 'xmlns:r=' not in text:
                    text = text.replace('<w:document ', '<w:document xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships" ')
                data = text.encode('utf-8')
            elif name == 'word/_rels/document.xml.rels':
                text = data.decode('utf-8')
                text = re.sub(r'\bns0:Relationships\b', 'Relationships', text)
                text = re.sub(r'\bns0:Relationship\b', 'Relationship', text)
                text = re.sub(r'\bxmlns:ns0=', 'xmlns=', text)
                data = text.encode('utf-8')
            entries[name] = data

    buf = io.BytesIO()
    with zipfile.ZipFile(buf, 'w', zipfile.ZIP_DEFLATED) as zw:
        for name, data in entries.items():
            zw.writestr(name, data)
    with open(path, 'wb') as f:
        f.write(buf.getvalue())
    print(f'Cleaned {path}, size: {len(buf.getvalue())}')

clean_docx('backend/internal/service/templates/template_soal_lms.docx')
clean_docx('backend/templates/template_soal_lms.docx')
