const sample = `Data percobaan kemudian dicatat pada tabel seperti terlihat berikut ini:

| No. | Waktu | Jumlah getaran |
| --- | --- | --- |
| 1. | 5 sekon | 2.5 getaran |
| 2. | 10 sekon | 5 getaran |
| 3. | 15 sekon | 7.5 getaran |

Berdasarkan informasi pada hasil percobaan di atas, hitunglah besarnya frekuensi dan periode bandul!`;

const tables = [];
let processed = sample.replace(/(?:(?:^|\n)[ \t]*\|[^\n]+\|[ \t]*(?:\n[ \t]*\|[^\n]+\|[ \t]*)+)/g, (match) => {
  const rawLines = match.trim().split('\n').map(l => l.trim()).filter(l => l.startsWith('|') && l.endsWith('|'));
  if (rawLines.length < 2) return match;
  const isSep = (line) => /^\|(?:\s*:?-+:?\s*\|)+$/.test(line);
  let headerCells = [];
  let dataRows = [];
  if (isSep(rawLines[1])) {
    headerCells = rawLines[0].slice(1, -1).split('|').map(c => c.trim());
    dataRows = rawLines.slice(2).map(l => l.slice(1, -1).split('|').map(c => c.trim()));
  } else {
    dataRows = rawLines.map(l => l.slice(1, -1).split('|').map(c => c.trim()));
  }
  let tableHtml = '<div class="my-4 overflow-x-auto rounded-lg border border-brand-border bg-white shadow-xs max-w-full"><table class="w-full text-left text-xs border-collapse">';
  if (headerCells.length > 0) {
    tableHtml += '<thead class="bg-brand-sand border-b border-brand-border font-bold text-brand-dark"><tr>';
    for (const h of headerCells) {
      tableHtml += `<th class="p-2.5 border-r border-brand-border last:border-r-0 text-center">${h}</th>`;
    }
    tableHtml += '</tr></thead>';
  }
  tableHtml += '<tbody class="divide-y divide-brand-border">';
  for (const row of dataRows) {
    tableHtml += '<tr class="hover:bg-brand-cream/20 transition-colors">';
    for (const cell of row) {
      tableHtml += `<td class="p-2 border-r border-brand-border last:border-r-0 text-center">${cell}</td>`;
    }
    tableHtml += '</tr>';
  }
  tableHtml += '</tbody></table></div>';
  tables.push(tableHtml);
  return `\n\n___TABLE_BLOCK_${tables.length - 1}___\n\n`;
});

console.log('Processed string with placeholder:');
console.log(processed);
console.log('\nGenerated Table HTML:');
console.log(tables[0]);
