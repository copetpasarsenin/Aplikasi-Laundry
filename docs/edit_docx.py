from docx import Document
from docx.oxml.ns import qn
import copy, os

doc = Document("Laporan_Proyek_2_Haikal & Richard (1).docx")

# 1. Remove row 4 from Table 3 (webhook settlement)
table = doc.tables[3]
print("Before removal - rows:", len(table.rows))
for j, row in enumerate(table.rows):
    print(f"  Row {j}: {' | '.join(c.text.strip() for c in row.cells)}")

# Remove the last data row (row index 4 = webhook settlement)
row_to_remove = table.rows[4]  # 0=header, 1-4=data rows
tr = row_to_remove._tr
tr.getparent().remove(tr)

print("\nAfter removal - rows:", len(table.rows))
for j, row in enumerate(table.rows):
    print(f"  Row {j}: {' | '.join(c.text.strip() for c in row.cells)}")

# 2. Fix paragraph text that mentions webhook callback
# Find the paragraph after Table 4.4 that mentions webhook
for i, p in enumerate(doc.paragraphs):
    if "notifikasi dari layanan pembayaran" in p.text.lower() or "pembaruan status dilakukan secara otomatis" in p.text.lower() or "webhook" in p.text.lower():
        print(f"\nFound paragraph {i} with webhook reference:")
        print(f"  Text: {p.text[:200]}")
        # Replace the text - remove the webhook sentence
        for run in p.runs:
            if "notifikasi" in run.text.lower() and "pembar" in run.text.lower():
                old = run.text
                # Remove the webhook sentence
                run.text = run.text.replace(
                    "Selain itu, sistem juga diuji dalam menerima notifikasi dari layanan pembayaran untuk memastikan pembaruan status dilakukan secara otomatis di dalam database.",
                    ""
                ).strip()
                print(f"  Replaced run text")
            elif "notifikasi dari layanan pembayaran" in run.text.lower():
                run.text = ""
                print(f"  Cleared webhook run")

# Also search more broadly
for i, p in enumerate(doc.paragraphs):
    full = p.text
    if "notifikasi dari layanan pembayaran" in full:
        print(f"\nStill found in para {i}: {full[:200]}")

# Save
output = "Laporan_Proyek_2_Haikal & Richard (1)_REVISED.docx"
doc.save(output)
print(f"\nSaved to: {output}")
