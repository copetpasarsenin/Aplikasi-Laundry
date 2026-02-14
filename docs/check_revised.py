import sys, io
sys.stdout = io.TextIOWrapper(sys.stdout.buffer, encoding='utf-8')
from docx import Document

doc = Document("Laporan_Proyek_2_Haikal & Richard (1)_REVISED.docx")

print("=" * 60)
print("CHECK 1: Tabel Pengujian Pembayaran (Table 3)")
print("=" * 60)
table = doc.tables[3]
for j, row in enumerate(table.rows):
    text = " | ".join(c.text.strip().replace('\n',' ') for c in row.cells)
    print(f"  Row {j}: {text}")

has_webhook = any("webhook" in c.text.lower() or "settlement" in c.text.lower() 
    for row in table.rows for c in row.cells)
print(f"\n  Webhook masih ada? {'YA - belum dihapus!' if has_webhook else 'TIDAK - sudah dihapus OK'}")

print("\n" + "=" * 60)
print("CHECK 2: Paragraf tentang webhook/settlement")
print("=" * 60)
found = False
for i, p in enumerate(doc.paragraphs):
    if any(kw in p.text.lower() for kw in ["webhook", "settlement", "notifikasi dari layanan pembayaran"]):
        print(f"  FOUND Para {i}: {p.text[:150]}")
        found = True
if not found:
    print("  OK - Tidak ada paragraf yang menyebut webhook/settlement")

print("\n" + "=" * 60)
print("CHECK 3: Paragraf penjelasan pembayaran")
print("=" * 60)
for i, p in enumerate(doc.paragraphs):
    if "pengujian pembayaran" in p.text.lower():
        print(f"  Para {i}: {p.text[:250]}")

print("\n" + "=" * 60)
print("CHECK 4: Jumlah gambar dalam dokumen")
print("=" * 60)
from docx.opc.constants import RELATIONSHIP_TYPE as RT
img_count = 0
for rel in doc.part.rels.values():
    if "image" in rel.reltype:
        img_count += 1
print(f"  Total gambar: {img_count}")
