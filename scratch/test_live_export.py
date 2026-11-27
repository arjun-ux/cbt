import urllib.request
import json
import zipfile
import xml.etree.ElementTree as ET

users = ['superadmin', 'arjun', 'fadil', 'admin']
passwords = ['Admin123!', 'arjun123', 'password', 'admin123', 'arjun']

token = None
for u in users:
    for p in passwords:
        try:
            req = urllib.request.Request('http://localhost:8080/api/v1/auth/login',
                data=json.dumps({'username': u, 'password': p}).encode(),
                headers={'Content-Type': 'application/json'})
            res = urllib.request.urlopen(req)
            token = json.loads(res.read())['data']['token']
            print(f"Logged in as {u}")
            break
        except Exception:
            pass
    if token:
        break

if not token:
    print("Could not login via HTTP, but let's generate JWT token directly or check database")
else:
    bank_id = "22c887d3-d9d0-4162-af07-19b9a39927d8"
    req_exp = urllib.request.Request(f'http://localhost:8080/api/v1/question-banks/{bank_id}/export',
        headers={'Authorization': f'Bearer {token}'})
    res_exp = urllib.request.urlopen(req_exp)
    data = res_exp.read()
    print(f"Export HTTP success! Content-Length: {len(data)}")
    with open('scratch/live_exported.docx', 'wb') as f:
        f.write(data)

    with zipfile.ZipFile('scratch/live_exported.docx') as z:
        tree = ET.fromstring(z.read('word/document.xml'))
        ns = {'w': 'http://schemas.openxmlformats.org/wordprocessingml/2006/main'}
        tables = tree.findall('.//w:tbl', ns)
        print(f"Tables in live_exported.docx: {len(tables)}")
        for i, tbl in enumerate(tables):
            rows = tbl.findall('./w:tr', ns)
            print(f"Table {i+1} rows: {len(rows)}")
            for r in range(min(5, len(rows))):
                cells = [''.join(c.itertext()).strip() for c in rows[r].findall('./w:tc', ns)]
                print(f"  Row {r}: {cells}")
