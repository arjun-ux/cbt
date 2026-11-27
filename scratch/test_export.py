import urllib.request
import json
import zipfile
import xml.etree.ElementTree as ET

# Login
req = urllib.request.Request('http://localhost:8080/api/v1/auth/login',
    data=json.dumps({'username': 'superadmin', 'password': 'Admin123!'}).encode(),
    headers={'Content-Type': 'application/json'})
res = urllib.request.urlopen(req)
token = json.loads(res.read())['data']['token']

# List question banks
req2 = urllib.request.Request('http://localhost:8080/api/v1/question-banks?limit=10',
    headers={'Authorization': 'Bearer ' + token})
res2 = urllib.request.urlopen(req2)
banks = json.loads(res2.read())['data']['items']
print("Found banks:")
for b in banks:
    print("ID:", b['id'], "| Title:", b['title'], "| Total Questions:", b.get('total_questions'))

# If there is a bank with questions, export it!
target_bank = None
for b in banks:
    if b.get('total_questions', 0) > 0:
        target_bank = b
        break

if not target_bank and banks:
    target_bank = banks[0]

if target_bank:
    bank_id = target_bank['id']
    print("\nTesting export for bank:", target_bank['title'], bank_id)
    req3 = urllib.request.Request(f'http://localhost:8080/api/v1/question-banks/{bank_id}/export',
        headers={'Authorization': 'Bearer ' + token})
    res3 = urllib.request.urlopen(req3)
    content = res3.read()
    print("Exported bytes:", len(content))
    with open('scratch/exported_test.docx', 'wb') as f:
        f.write(content)
    
    # Inspect exported docx
    with zipfile.ZipFile('scratch/exported_test.docx') as z:
        doc_xml = z.read('word/document.xml')
        tree = ET.fromstring(doc_xml)
        ns = {'w': 'http://schemas.openxmlformats.org/wordprocessingml/2006/main'}
        tables = tree.findall('.//w:tbl', ns)
        print(f"Tables in exported docx: {len(tables)}")
        for i, tbl in enumerate(tables):
            rows = tbl.findall('./w:tr', ns)
            print(f"Table {i+1} rows: {len(rows)}")
            for r_idx in range(min(len(rows), 8)):
                cells = rows[r_idx].findall('./w:tc', ns)
                texts = [''.join(c.itertext()).strip() for c in cells]
                print(f"  Row {r_idx}: {texts}")
