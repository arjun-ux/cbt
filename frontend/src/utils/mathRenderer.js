import katex from 'katex'

/**
 * Render LaTeX formula directly to HTML string
 */
export function renderLatexOnly(latex, isBlock = false) {
  if (!latex || typeof latex !== 'string') return ''
  try {
    return katex.renderToString(latex.trim(), {
      displayMode: isBlock,
      throwOnError: false
    })
  } catch {
    return latex
  }
}

/**
 * Pola karakter aksara Arab (Unicode Arabic Blocks):
 * - Arabic: \u0600-\u06FF
 * - Arabic Supplement: \u0750-\u077F
 * - Arabic Extended-A/B: \u0870-\u08FF
 * - Arabic Presentation Forms-A: \uFB50-\uFDFF
 * - Arabic Presentation Forms-B: \uFE70-\uFEFF
 */
export const ARABIC_CHAR_PATTERN = '[\\u0600-\\u06FF\\u0750-\\u077F\\u0870-\\u08FF\\uFB50-\\uFDFF\\uFE70-\\uFEFF]'
export const ARABIC_TEST_REGEX = new RegExp(ARABIC_CHAR_PATTERN)
export const ARABIC_PHRASE_REGEX = new RegExp(
  `(${ARABIC_CHAR_PATTERN}+(?:[ \\t\\u00A0\\u200C\\u200D]+${ARABIC_CHAR_PATTERN}+)*)`,
  'g'
)

/**
 * Pola karakter aksara Jawa (Unicode Javanese Block: \uA980-\uA9DF)
 */
export const JAVANESE_CHAR_PATTERN = '[\\uA980-\\uA9DF]'
export const JAVANESE_TEST_REGEX = new RegExp(JAVANESE_CHAR_PATTERN)
export const JAVANESE_PHRASE_REGEX = new RegExp(
  `(${JAVANESE_CHAR_PATTERN}+(?:[ \\t\\u00A0]+${JAVANESE_CHAR_PATTERN}+)*)`,
  'g'
)

/**
 * Membungkus frasa aksara Arab di dalam string HTML dengan elemen isolasi BiDi
 * dan styling tipografi khusus (.text-arabic). Tag HTML dan atribut tidak akan tersentuh.
 */
export function wrapArabicInHtml(html) {
  if (!html || typeof html !== 'string') return ''
  if (!ARABIC_TEST_REGEX.test(html)) return html

  return html.replace(/(<[^>]+>)|([^<]+)/g, (match, tag, text) => {
    if (tag) return tag
    if (text) {
      return text.replace(ARABIC_PHRASE_REGEX, '<span class="text-arabic" dir="rtl">$1</span>')
    }
    return match
  })
}

/**
 * Membungkus frasa aksara Jawa di dalam string HTML dengan styling tipografi khusus (.text-javanese)
 */
export function wrapJavaneseInHtml(html) {
  if (!html || typeof html !== 'string') return ''
  if (!JAVANESE_TEST_REGEX.test(html)) return html

  return html.replace(/(<[^>]+>)|([^<]+)/g, (match, tag, text) => {
    if (tag) return tag
    if (text) {
      return text.replace(JAVANESE_PHRASE_REGEX, '<span class="text-javanese">$1</span>')
    }
    return match
  })
}

/**
 * Render text containing LaTeX formulas:
 * - Block math: $$ ... $$ -> <div class="my-3 flex justify-center overflow-x-auto py-1">...</div>
 * - Inline math: $ ... $ -> <span class="inline-math">...</span>
 *
 * Includes HTML escaping for safety, preservation of newlines, markdown formatting,
 * and optional automatic Arabic script typography isolation.
 */
export function renderMathAndText(text, options = {}) {
  if (!text || typeof text !== 'string') return ''
  const enableArabic = options?.enableArabic !== false
  const enableJavanese = options?.enableJavanese !== false

  // 1. Ekstraksi dan render block math: $$ ... $$ atau \[ ... \]
  const blocks = []
  let processed = text.replace(/(?:\$\$([\s\S]+?)\$\$|\\\[([\s\S]+?)\\\])/g, (match, f1, f2) => {
    const formula = f1 || f2
    try {
      const rendered = katex.renderToString(formula.trim(), {
        displayMode: true,
        throwOnError: false
      })
      blocks.push(`<div class="my-4 flex justify-center overflow-x-auto py-2 bg-white rounded-lg border border-brand-border/60 shadow-xs p-3">${rendered}</div>`)
      return `___MATH_BLOCK_${blocks.length - 1}___`
    } catch {
      return match
    }
  })

  // 2. Ekstraksi dan render inline math: $ ... $ atau \( ... \)
  const inlines = []
  // Hindari mencocokkan string harga/uang seperti $10.000 atau mata uang tanpa penutup
  processed = processed.replace(/(?:(?<!\$)\$([^\$\n]+?)\$(?!\$)|\\\(([\s\S]+?)\\\))/g, (match, f1, f2) => {
    const formula = f1 || f2
    try {
      const rendered = katex.renderToString(formula.trim(), {
        displayMode: false,
        throwOnError: false
      })
      inlines.push(`<span class="inline-math px-1 py-0.5 rounded bg-brand-cream/40">${rendered}</span>`)
      return `___MATH_INLINE_${inlines.length - 1}___`
    } catch {
      return match
    }
  })

  // 3. Ekstraksi blok kode markdown: ``` ... ```
  const codeBlocks = []
  processed = processed.replace(/```([a-zA-Z0-9]*)\n([\s\S]*?)```/g, (match, lang, code) => {
    const escapedCode = code.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
    codeBlocks.push(`<pre class="p-3 my-3 rounded-lg bg-stone-900 text-stone-100 font-mono text-xs overflow-x-auto"><code>${escapedCode}</code></pre>`)
    return `___CODE_BLOCK_${codeBlocks.length - 1}___`
  })

  // 4a. Ekstraksi gambar Markdown: ![alt](url) dan 4b. gambar HTML: <img ... />
  const imageItems = []
  const formatImgSrc = (url) => {
    if (!url) return ''
    let clean = url.trim().replace(/\\/g, '/')
    if (clean.startsWith('http://') || clean.startsWith('https://') || clean.startsWith('data:') || clean.startsWith('blob:')) {
      return clean
    }
    if (!clean.startsWith('/')) {
      clean = '/' + clean
    }
    return clean
  }

  const escapeAttr = (val) => (val || '').replace(/"/g, '&quot;').replace(/</g, '&lt;').replace(/>/g, '&gt;')

  const registerImageToken = (rawUrl, rawAlt) => {
    const safeUrl = formatImgSrc(rawUrl)
    const cleanAlt = (rawAlt || '').trim()
    const safeAlt = escapeAttr(cleanAlt)
    imageItems.push({ safeUrl, cleanAlt, safeAlt })
    return `___IMAGE_TOKEN_${imageItems.length - 1}___`
  }

  processed = processed.replace(/!\[([^\]]*)\]\(([^)]+)\)/g, (_, alt, url) => {
    return registerImageToken(url, alt)
  })

  processed = processed.replace(/<img\s+([^>]+)>/gi, (_, attrs) => {
    const srcMatch = attrs.match(/src=["']([^"']+)["']/i)
    const altMatch = attrs.match(/alt=["']([^"']*)["']/i)
    return registerImageToken(srcMatch ? srcMatch[1] : '', altMatch ? altMatch[1] : '')
  })

  // 4c. Ekstraksi tabel Markdown: | col1 | col2 | ...
  const tables = []
  const tableBlockRegex = /(?:(?:^|\n)[ \t]*\|[^\n]+\|[ \t]*(?:\r?\n[ \t]*\|[^\n]+\|[ \t]*)+)/g
  processed = processed.replace(tableBlockRegex, (match) => {
    const rawLines = match.trim().split(/\r?\n/).map(l => l.trim()).filter(l => l.startsWith('|') && l.endsWith('|'))
    if (rawLines.length < 2) return match

    const isDelimiterRow = (line) => /^\|(?:\s*:?-+:?\s*\|)+$/.test(line)
    if (!isDelimiterRow(rawLines[1])) return match

    const parseCells = (line) => line.slice(1, -1).split('|').map(c => c.trim())

    const headerCells = parseCells(rawLines[0])
    const delimiterCells = parseCells(rawLines[1])
    const bodyRows = rawLines.slice(2)

    // Deteksi alignment kolom (:---, :---:, ---:)
    const alignments = delimiterCells.map(d => {
      const left = d.startsWith(':')
      const right = d.endsWith(':')
      if (left && right) return 'text-center'
      if (right) return 'text-right'
      if (left) return 'text-left'
      return 'text-center'
    })

    let tableHtml = '<div class="my-4 overflow-x-auto rounded-lg border border-brand-border bg-white shadow-xs max-w-full">'
    tableHtml += '<table class="min-w-full divide-y divide-brand-border text-xs sm:text-sm border-collapse">'

    // Render thead
    if (headerCells.length > 0) {
      tableHtml += '<thead class="bg-brand-sand border-b border-brand-border font-bold text-brand-dark">'
      tableHtml += '<tr>'
      headerCells.forEach((cell, idx) => {
        const align = alignments[idx] || 'text-center'
        const safeCell = cell.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
        tableHtml += `<th scope="col" class="px-4 py-2.5 font-semibold text-brand-dark border-r last:border-r-0 border-brand-border ${align}">${safeCell}</th>`
      })
      tableHtml += '</tr></thead>'
    }

    // Render tbody
    tableHtml += '<tbody class="divide-y divide-brand-border text-brand-dark">'
    bodyRows.forEach((rowLine, rIdx) => {
      const cells = parseCells(rowLine)
      const rowBg = rIdx % 2 === 0 ? 'bg-white' : 'bg-brand-cream/20'
      tableHtml += `<tr class="${rowBg} hover:bg-brand-cream/30 transition-colors">`
      cells.forEach((cell, cIdx) => {
        const align = alignments[cIdx] || 'text-center'
        const safeCell = cell.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
        tableHtml += `<td class="px-4 py-2 text-brand-dark border-r last:border-r-0 border-brand-border whitespace-normal ${align}">${safeCell}</td>`
      })
      tableHtml += '</tr>'
    })
    tableHtml += '</tbody></table></div>'

    tables.push(tableHtml)
    return `___TABLE_BLOCK_${tables.length - 1}___`
  })

  // 5. Ekstraksi tautan Markdown: [label](url)
  const links = []
  processed = processed.replace(/\[([^\]]+)\]\(([^)]+)\)/g, (match, label, url) => {
    const cleanUrl = url.trim()
    const safeUrl = /^javascript:/i.test(cleanUrl) ? '#' : cleanUrl
    const safeLabel = label.replace(/</g, '&lt;').replace(/>/g, '&gt;')
    const renderedLabel = enableArabic ? wrapArabicInHtml(safeLabel) : safeLabel
    links.push(`<a href="${safeUrl}" target="_blank" rel="noopener noreferrer" class="text-brand-primary underline hover:text-brand-primaryDark font-medium">${renderedLabel}</a>`)
    return `___LINK_BLOCK_${links.length - 1}___`
  })

  // 6. Escape HTML pada teks biasa agar aman dari XSS
  processed = processed
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')

  // 7. Format Markdown Teks (Heading, Bold, Italic, Code, List, Quote)
  processed = processed.replace(/^### (.*$)/gim, '<h3 dir="auto" class="text-sm sm:text-base font-bold text-brand-dark mt-4 mb-1.5">$1</h3>')
  processed = processed.replace(/^## (.*$)/gim, '<h2 dir="auto" class="text-base sm:text-lg font-bold text-brand-dark mt-5 mb-2 pb-1 border-b border-brand-border">$1</h2>')
  processed = processed.replace(/^# (.*$)/gim, '<h1 dir="auto" class="text-lg sm:text-xl font-extrabold text-brand-dark mt-6 mb-2.5 pb-1 border-b border-brand-border">$1</h1>')

  processed = processed.replace(/\*\*(.*?)\*\*/g, '<strong class="font-bold text-brand-dark">$1</strong>')
  processed = processed.replace(/\*(.*?)\*/g, '<em class="italic">$1</em>')
  processed = processed.replace(/`([^`]+)`/g, '<code class="px-1.5 py-0.5 rounded bg-brand-cream/80 text-brand-dark font-mono text-xs border border-brand-border/40">$1</code>')
  processed = processed.replace(/^\s*-\s+(.*$)/gim, '<li dir="auto" class="ml-4 list-disc text-brand-dark leading-relaxed">$1</li>')
  processed = processed.replace(/^\s*>\s+(.*$)/gim, '<blockquote dir="auto" class="pl-3 border-l-4 border-brand-primary text-brand-muted italic my-2">$1</blockquote>')

  // 8. Konversi baris baru menjadi <br />
  processed = processed.replace(/\n/g, '<br />')
  // Bersihkan tag <br /> di sekitar elemen blok tabel agar spasi vertikal proporsional
  processed = processed.replace(/(?:<br \/>\s*)*(___TABLE_BLOCK_\d+___)(?:\s*<br \/>)*/g, '$1')

  // 8.2. Tata letak gambar:
  // - Baris khusus gambar tunggal -> blok gambar rapi di bawah paragraf
  // - Baris khusus multi-gambar berurutan -> grid/baris sejajar berdampingan
  // - Gambar di tengah/awal/akhir kalimat sebaris teks -> inline sejajar teks
  const images = []
  if (imageItems.length > 0) {
    const renderBlockFigure = (item, isGalleryItem = false) => {
      const imgSizeClass = isGalleryItem
        ? 'max-w-full max-h-64 h-auto object-contain rounded'
        : 'max-w-full max-h-[420px] h-auto object-contain rounded'
      const figureClass = isGalleryItem ? 'm-0 max-w-full' : 'my-3 max-w-full'
      return `<figure class="${figureClass}"><div class="inline-block max-w-full overflow-hidden rounded-lg border border-brand-border bg-white shadow-xs p-1"><img src="${item.safeUrl}" alt="${item.safeAlt}" class="${imgSizeClass}" loading="lazy" /></div>${item.cleanAlt ? `<figcaption class="mt-1 text-xs text-brand-muted font-medium italic">${item.safeAlt}</figcaption>` : ''}</figure>`
    }

    const renderInlineImage = (item) => {
      return `<span class="inline-block align-middle mx-1 my-0.5 max-w-full overflow-hidden rounded-md border border-brand-border bg-white shadow-2xs p-0.5"><img src="${item.safeUrl}" alt="${item.safeAlt}" class="inline-block max-h-40 w-auto max-w-full object-contain rounded" loading="lazy" /></span>`
    }

    const imageOnlyLineRegex = /^(?:\s*___IMAGE_TOKEN_\d+___\s*)+$/
    const rawLines = processed.split('<br />')
    const rebuiltParts = []

    for (let i = 0; i < rawLines.length; i++) {
      const line = rawLines[i]
      if (imageOnlyLineRegex.test(line)) {
        const groupIndices = []
        const collectFromLine = (ln) => {
          ln.replace(/___IMAGE_TOKEN_(\d+)___/g, (_, idx) => {
            groupIndices.push(Number(idx))
            return ''
          })
        }
        collectFromLine(line)

        // Gabungkan baris gambar berikutnya yang berurutan (termasuk bila dipisahkan maksimal 1 baris kosong)
        while (i + 1 < rawLines.length) {
          if (imageOnlyLineRegex.test(rawLines[i + 1])) {
            i++
            collectFromLine(rawLines[i])
          } else if (rawLines[i + 1].trim() === '' && i + 2 < rawLines.length && imageOnlyLineRegex.test(rawLines[i + 2])) {
            i += 2
            collectFromLine(rawLines[i])
          } else {
            break
          }
        }

        if (groupIndices.length > 1) {
          const galleryHtml = `<div class="my-3 flex flex-wrap items-start gap-3">${groupIndices.map(idx => renderBlockFigure(imageItems[idx], true)).join('')}</div>`
          images.push(galleryHtml)
        } else {
          images.push(renderBlockFigure(imageItems[groupIndices[0]], false))
        }

        // Hapus baris kosong tepat sebelum/sesudah blok gambar agar jarak vertikal tidak ganda
        while (rebuiltParts.length > 0 && rebuiltParts[rebuiltParts.length - 1] === '') {
          rebuiltParts.pop()
        }
        rebuiltParts.push(`___IMAGE_BLOCK_${images.length - 1}___`)
        while (i + 1 < rawLines.length && rawLines[i + 1].trim() === '') {
          i++
        }
      } else {
        const withInlineImgs = line.replace(/___IMAGE_TOKEN_(\d+)___/g, (_, idx) => {
          images.push(renderInlineImage(imageItems[Number(idx)]))
          return `___IMAGE_BLOCK_${images.length - 1}___`
        })
        rebuiltParts.push(withInlineImgs)
      }
    }

    processed = rebuiltParts.join('<br />')
    processed = processed.replace(/(?:<br \/>\s*)*(___IMAGE_BLOCK_\d+___)(?:\s*<br \/>)*/g, (match, token) => {
      // Pertahankan jeda baris untuk gambar inline di dalam baris teks; hanya blok <figure>/<div> yang tidak perlu <br /> pembungkus
      const idx = Number(token.match(/\d+/)[0])
      const html = images[idx] || ''
      if (html.startsWith('<span ')) return match
      return token
    })
  }

  // 8.5. Bungkus frasa aksara Arab jika enableArabic aktif
  if (enableArabic) {
    processed = wrapArabicInHtml(processed)
  }

  // 8.6. Bungkus frasa aksara Jawa jika enableJavanese aktif
  if (enableJavanese) {
    processed = wrapJavaneseInHtml(processed)
  }

  // 9. Pulihkan seluruh token placeholder
  processed = processed.replace(/___LINK_BLOCK_(\d+)___/g, (_, id) => links[Number(id)])
  processed = processed.replace(/___TABLE_BLOCK_(\d+)___/g, (_, id) => tables[Number(id)])
  processed = processed.replace(/___IMAGE_BLOCK_(\d+)___/g, (_, id) => images[Number(id)])
  processed = processed.replace(/___CODE_BLOCK_(\d+)___/g, (_, id) => codeBlocks[Number(id)])
  processed = processed.replace(/___MATH_INLINE_(\d+)___/g, (_, id) => inlines[Number(id)])
  processed = processed.replace(/___MATH_BLOCK_(\d+)___/g, (_, id) => blocks[Number(id)])

  return processed
}

/**
 * Render konten soal ujian dengan dukungan KaTeX dan aksara Arab otomatis
 */
export function renderCourseContent(text) {
  return renderMathAndText(text, { enableArabic: true })
}

/**
 * Kumpulan template frasa Arab siap pakai untuk materi pembelajaran
 */
export const ARABIC_PRESETS = [
  { label: 'Basmalah', text: 'بِسْمِ اللَّهِ الرَّحْمَٰنِ الرَّحِيمِ', tip: 'Dengan nama Allah Yang Maha Pengasih lagi Maha Penyayang' },
  { label: 'Hamdalah', text: 'الْحَمْدُ لِلَّهِ رَبِّ الْعَالَمِينَ', tip: 'Segala puji bagi Allah Tuhan semesta alam' },
  { label: 'Salam Lengkap', text: 'السَّلَامُ عَلَيْكُمْ وَرَحْمَةُ اللَّهِ وَبَرَكَاتُهُ', tip: 'Ucapan salam pembuka islami lengkap' },
  { label: 'Taawwudz', text: 'أَعُوذُ بِاللَّهِ مِنَ الشَّيْطَانِ الرَّجِيمِ', tip: 'Permohonan perlindungan kepada Allah' },
  { label: 'Tasbih', text: 'سُبْحَانَ اللَّهِ', tip: 'Maha Suci Allah' },
  { label: 'Takbir', text: 'اللَّهُ أَكْبَرُ', tip: 'Allah Maha Besar' },
  { label: 'Tahlil', text: 'لَا إِلَٰهَ إِلَّا اللَّهُ', tip: 'Tiada tuhan selain Allah' },
  { label: 'Shalawat', text: 'اللَّهُمَّ صَلِّ عَلَى سَيِّدِنَا مُحَمَّدٍ', tip: 'Shalawat kepada Nabi Muhammad SAW' },
  { label: 'Hauqalah', text: 'لَا حَوْلَ وَلَا قُوَّةَ إِلَّا بِاللَّهِ', tip: 'Tiada daya dan kekuatan kecuali dari Allah' },
  { label: 'Istighfar', text: 'أَسْتَغْفِرُ اللَّهَ الْعَظِيمَ', tip: 'Aku memohon ampun kepada Allah Yang Maha Agung' }
]

/**
 * Categorized LaTeX presets for Mathematics and Physics with pre-rendered KaTeX
 */
export const MATH_CATEGORIES = [
  {
    category: 'Matematika SMP & SMA',
    items: [
      { label: 'Pecahan', latex: '\\frac{a}{b}', tip: 'Pecahan pembilang dan penyebut' },
      { label: 'Pangkat / Eksponen', latex: 'x^{n}', tip: 'x pangkat n' },
      { label: 'Akar Kuadrat', latex: '\\sqrt{x}', tip: 'Akar kuadrat bilangan' },
      { label: 'Akar Pangkat n', latex: '\\sqrt[n]{x}', tip: 'Akar pangkat n dari x' },
      { label: 'Teorema Pythagoras', latex: 'a^2 + b^2 = c^2', tip: 'Segitiga siku-siku' },
      { label: 'Persamaan Linear', latex: 'y = mx + c', tip: 'Persamaan garis lurus' },
      { label: 'Rumus ABC (Kuadrat)', latex: 'x = \\frac{-b \\pm \\sqrt{b^2 - 4ac}}{2a}', isBlock: true, tip: 'Akar persamaan kuadrat' },
      { label: 'Bentuk Kuadrat Aljabar', latex: '(a + b)^2 = a^2 + 2ab + b^2', isBlock: true, tip: 'Bentuk kuadrat suku dua' }
    ]
  },
  {
    category: 'Fisika & IPA',
    items: [
      { label: 'Kecepatan', latex: 'v = \\frac{s}{t}', tip: 'Kecepatan = jarak / waktu' },
      { label: 'Percepatan', latex: 'a = \\frac{\\Delta v}{\\Delta t}', tip: 'Percepatan rata-rata' },
      { label: 'Hukum Newton II', latex: 'F = m \\cdot a', tip: 'Gaya = massa x percepatan' },
      { label: 'Massa Jenis', latex: '\\rho = \\frac{m}{V}', tip: 'Massa jenis zat' },
      { label: 'Tekanan', latex: 'P = \\frac{F}{A}', tip: 'Tekanan = gaya / luas penampang' },
      { label: 'Energi Kinetik', latex: 'E_k = \\frac{1}{2} m v^2', isBlock: true, tip: 'Energi benda bergerak' },
      { label: 'Energi Potensial', latex: 'E_p = m \\cdot g \\cdot h', tip: 'Energi gravitasi' },
      { label: 'Hukum Ohm', latex: 'V = I \\cdot R', tip: 'Tegangan = kuat arus x hambatan' },
      { label: 'Daya Listrik', latex: 'P = V \\cdot I', tip: 'Daya = tegangan x arus' },
      { label: 'Kalor Termal', latex: 'Q = m \\cdot c \\cdot \\Delta T', tip: 'Perubahan kalor' }
    ]
  }
]

/**
 * Kumpulan template frasa Aksara Jawa siap pakai untuk materi pembelajaran & bank soal
 */
export const JAVANESE_PRESETS = [
  { label: 'Sugeng Rawuh', text: 'ꦱꦸꦒꦼꦁꦫꦮꦸꦃ', tip: 'Selamat Datang' },
  { label: 'Matur Nuwun', text: 'ꦩꦠꦸꦂꦤꦸꦮꦸꦤ꧀', tip: 'Terima Kasih' },
  { label: 'Sugeng Enjang', text: 'ꦱꦸꦒꦼꦁꦲꦺꦚ꧀ꦗꦁ', tip: 'Selamat Pagi' },
  { label: 'Sugeng Siang', text: 'ꦱꦸꦒꦼꦁꦱꦶꦪꦁ', tip: 'Selamat Siang' },
  { label: 'Sugeng Dalu', text: 'ꦱꦸꦒꦼꦁꦢꦭꦸ', tip: 'Selamat Malam' },
  { label: 'Nyuwun Pangapunten', text: 'ꦚꦸꦮꦸꦤ꧀ꦥꦔꦥꦸꦤ꧀ꦠꦼꦤ꧀', tip: 'Mohon Maaf' },
  { label: 'Tut Wuri Handayani', text: 'ꦠꦸꦠ꧀ꦮꦸꦫꦶꦲꦤ꧀ꦢꦪꦤꦶ', tip: 'Semboyan Pendidikan Nasional' },
  { label: 'Basa Jawa', text: 'ꦧꦱꦗꦮ', tip: 'Bahasa Jawa' },
  { label: 'Sura Dira Jayaningrat', text: 'ꦱꦸꦫꦢꦶꦫꦗꦪꦤꦶꦁꦫꦠ꧀', tip: 'Kutipan Falsafah Luhur Jawa' },
  { label: 'Pancasila', text: 'ꦥꦚ꧀ꦕꦱꦶꦭ', tip: 'Dasar Negara Pancasila' }
]

/**
 * Palet Papan Ketik Aksara Jawa Terstruktur
 */
export const JAVANESE_PALETTE = {
  nglegena: [
    { char: 'ꦲ', name: 'Ha' }, { char: 'ꦤ', name: 'Na' }, { char: 'ꦕ', name: 'Ca' }, { char: 'ꦫ', name: 'Ra' }, { char: 'ꦏ', name: 'Ka' },
    { char: 'ꦢ', name: 'Da' }, { char: 'ꦠ', name: 'Ta' }, { char: 'ꦱ', name: 'Sa' }, { char: 'ꦮ', name: 'Wa' }, { char: 'ꦭ', name: 'La' },
    { char: 'ꦥ', name: 'Pa' }, { char: 'ꦝ', name: 'Dha' }, { char: 'ꦗ', name: 'Ja' }, { char: 'ꦪ', name: 'Ya' }, { char: 'ꦚ', name: 'Nya' },
    { char: 'ꦩ', name: 'Ma' }, { char: 'ꦒ', name: 'Ga' }, { char: 'ꦧ', name: 'Ba' }, { char: 'ꦛ', name: 'Tha' }, { char: 'ꦔ', name: 'Nga' }
  ],
  sandhanganSwara: [
    { char: 'ꦶ', name: 'Wulu (i)', desc: 'Vokal i' },
    { char: 'ꦸ', name: 'Suku (u)', desc: 'Vokal u' },
    { char: 'ꦺ', name: 'Taling (é)', desc: 'Vokal é / e tempe' },
    { char: 'ꦼ', name: 'Pepet (e)', desc: 'Vokal e / e sega' },
    { char: 'ꦺꦴ', name: 'Taling Tarung (o)', desc: 'Vokal o' }
  ],
  sandhanganPanyigeg: [
    { char: 'ꦃ', name: 'Wignyan (-h)', desc: 'Konsonan akhir h' },
    { char: 'ꦂ', name: 'Layar (-r)', desc: 'Konsonan akhir r' },
    { char: 'ꦁ', name: 'Cecak (-ng)', desc: 'Konsonan akhir ng' },
    { char: '꧀', name: 'Pangkon / Paten', desc: 'Pematuk konsonan mati' }
  ],
  sandhanganWyanjana: [
    { char: 'ꦿ', name: 'Cakra (-ra)', desc: 'Sisipan konsonan ra' },
    { char: 'ꦽ', name: 'Keret (-re)', desc: 'Sisipan konsonan re' },
    { char: 'ꦾ', name: 'Pengkal (-ya)', desc: 'Sisipan konsonan ya' }
  ],
  pasangan: [
    { char: '꧀ꦲ', name: 'Pas. Ha' }, { char: '꧀ꦤ', name: 'Pas. Na' }, { char: '꧀ꦕ', name: 'Pas. Ca' }, { char: '꧀ꦫ', name: 'Pas. Ra' }, { char: '꧀ꦏ', name: 'Pas. Ka' },
    { char: '꧀ꦢ', name: 'Pas. Da' }, { char: '꧀ꦠ', name: 'Pas. Ta' }, { char: '꧀ꦱ', name: 'Pas. Sa' }, { char: '꧀ꦮ', name: 'Pas. Wa' }, { char: '꧀ꦭ', name: 'Pas. La' },
    { char: '꧀ꦥ', name: 'Pas. Pa' }, { char: '꧀ꦝ', name: 'Pas. Dha' }, { char: '꧀ꦗ', name: 'Pas. Ja' }, { char: '꧀ꦪ', name: 'Pas. Ya' }, { char: '꧀ꦚ', name: 'Pas. Nya' },
    { char: '꧀ꦩ', name: 'Pas. Ma' }, { char: '꧀ꦒ', name: 'Pas. Ga' }, { char: '꧀ꦧ', name: 'Pas. Ba' }, { char: '꧀ꦛ', name: 'Pas. Tha' }, { char: '꧀ꦔ', name: 'Pas. Nga' }
  ],
  angka: [
    { char: '꧐', name: '0' }, { char: '꧑', name: '1' }, { char: '꧒', name: '2' }, { char: '꧓', name: '3' }, { char: '꧔', name: '4' },
    { char: '꧕', name: '5' }, { char: '꧖', name: '6' }, { char: '꧗', name: '7' }, { char: '꧘', name: '8' }, { char: '꧙', name: '9' }
  ],
  tandaBaca: [
    { char: '꧋', name: 'Adeg-adeg', desc: 'Tanda awal paragraf' },
    { char: '꧈', name: 'Pada Lingsa (Koma)', desc: 'Tanda koma' },
    { char: '꧉', name: 'Pada Lungsi (Titik)', desc: 'Tanda titik' },
    { char: '꧇', name: 'Pada Pangkat', desc: 'Pengapit angka' }
  ]
}

/**
 * Transliterasi sederhana Latin ke Aksara Jawa (Carakan)
 */
export function transliterateLatinToJavanese(input) {
  if (!input || typeof input !== 'string') return ''

  const text = input.toLowerCase()
  let result = ''
  let i = 0

  const DIGITS = {
    '0': '꧐', '1': '꧑', '2': '꧒', '3': '꧓', '4': '꧔',
    '5': '꧕', '6': '꧖', '7': '꧗', '8': '꧘', '9': '꧙'
  }

  const CONSONANTS = {
    'ng': 'ꦔ',
    'ny': 'ꦚ',
    'th': 'ꦛ',
    'dh': 'ꦝ',
    'h': 'ꦲ',
    'n': 'ꦤ',
    'c': 'ꦕ',
    'r': 'ꦫ',
    'k': 'ꦏ',
    'd': 'ꦢ',
    't': 'ꦠ',
    's': 'ꦱ',
    'w': 'ꦮ',
    'l': 'ꦭ',
    'p': 'ꦥ',
    'j': 'ꦗ',
    'y': 'ꦪ',
    'm': 'ꦩ',
    'g': 'ꦒ',
    'b': 'ꦧ'
  }

  const VOWELS = {
    'a': '',
    'i': 'ꦶ',
    'u': 'ꦸ',
    'é': 'ꦺ',
    'e': 'ꦼ',
    'è': 'ꦺ',
    'o': 'ꦺꦴ'
  }

  const VOWELS_STANDALONE = {
    'a': 'ꦲ',
    'i': 'ꦲꦶ',
    'u': 'ꦲꦸ',
    'é': 'ꦲꦺ',
    'e': 'ꦲꦼ',
    'è': 'ꦲꦺ',
    'o': 'ꦲꦺꦴ'
  }

  while (i < text.length) {
    const char = text[i]

    if (DIGITS[char]) {
      result += DIGITS[char]
      i++
      continue
    }

    if (char === ' ') {
      result += ' '
      i++
      continue
    }
    if (char === ',') {
      result += '꧈ '
      i++
      continue
    }
    if (char === '.') {
      result += '꧉ '
      i++
      continue
    }
    if (char === ':') {
      result += '꧇'
      i++
      continue
    }

    let c2 = text.substr(i, 2)
    let c1 = text.substr(i, 1)
    let cons = null
    let consLen = 0

    if (c2.length === 2 && CONSONANTS[c2]) {
      cons = CONSONANTS[c2]
      consLen = 2
    } else if (CONSONANTS[c1]) {
      cons = CONSONANTS[c1]
      consLen = 1
    }

    if (cons) {
      i += consLen

      let wyanjana = ''
      if (text[i] === 'r' && (i + 1 < text.length && /^[aiueoéè]/.test(text[i + 1]))) {
        wyanjana = 'ꦿ'
        i++
      } else if (text[i] === 'y' && (i + 1 < text.length && /^[aiueoéè]/.test(text[i + 1]))) {
        wyanjana = 'ꦾ'
        i++
      }

      let v = text[i]
      if (v && VOWELS[v] !== undefined) {
        result += cons + wyanjana + VOWELS[v]
        i++
      } else {
        if (consLen === 2 && c2 === 'ng') {
          result += 'ꦁ'
        } else if (consLen === 1 && c1 === 'r') {
          result += 'ꦂ'
        } else if (consLen === 1 && c1 === 'h') {
          result += 'ꦃ'
        } else {
          result += cons + '꧀'
        }
      }
      continue
    }

    if (VOWELS_STANDALONE[char]) {
      result += VOWELS_STANDALONE[char]
      i++
      continue
    }

    result += char
    i++
  }

  return result
}
