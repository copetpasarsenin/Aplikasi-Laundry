from docx import Document

doc = Document("Laporan_Proyek_2_Haikal & Richard (1)_REVISED.docx")

search_texts = [
    "Pengelolaan pemesanan laundry dan pencatatan transaksi masih dilakukan secara manual",
    "Belum tersedia sistem terpusat untuk mengelola data pelanggan",
    "Mekanisme pembayaran belum terintegrasi dengan sistem"
]

print("Searching for text...")
for i, p in enumerate(doc.paragraphs):
    for text in search_texts:
        if text.lower() in p.text.lower():
            print(f"Found at Para {i}: {p.text}")
            
# Also check lists (paragraphs with style like 'List Paragraph')
