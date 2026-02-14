from docx import Document

doc = Document("Laporan_Proyek_2_Haikal & Richard (1).docx")

# Find tables with "webhook" or "settlement" content
for i, table in enumerate(doc.tables):
    for j, row in enumerate(table.rows):
        text = " | ".join(cell.text.strip() for cell in row.cells)
        if any(kw in text.lower() for kw in ["webhook", "settlement", "callback", "payment"]):
            print(f"Table {i}, Row {j}: {text}")

print("\n--- Looking for paragraphs about webhook ---")
for i, p in enumerate(doc.paragraphs):
    if any(kw in p.text.lower() for kw in ["webhook", "settlement", "callback"]):
        print(f"Para {i}: {p.text[:120]}")
