from docx import Document

doc = Document("Laporan_Proyek_2_Haikal & Richard (1)_REVISED.docx")

replacements = {
    "Pengelolaan pemesanan laundry dan pencatatan transaksi masih dilakukan secara manual.": 
    "Pencatatan transaksi dan pengelolaan pesanan masih dilakukan secara manual.",
    
    "Belum tersedia sistem terpusat untuk mengelola data pelanggan dan memantau status pesanan secara real-time, sehingga menyulitkan proses pelayanan.":
    "Data pelanggan dan status pesanan belum terkelola secara terpusat dalam satu sistem.",
    
    "Mekanisme pembayaran belum terintegrasi dengan sistem dan belum mendukung proses pembayaran digital secara terstruktur.":
    "Sistem pembayaran belum terintegrasi dengan layanan pembayaran digital (payment gateway)."
}

count = 0
for p in doc.paragraphs:
    original = p.text.strip()
    if original in replacements:
        print(f"Replacing:\n  {original}\nWith:\n  {replacements[original]}\n")
        p.text = replacements[original]
        count += 1

if count == 0:
    print("Warning: No exact matches found. Trying partial match...")
    # Fallback for partial matches if needed, but let's see finding exact first
    for p in doc.paragraphs:
        for old, new in replacements.items():
            if old in p.text and len(p.text) < len(old) + 5: # Close match
                p.text = new
                print(f"Replaced partial match: {old[:20]}...")
                count += 1

doc.save("Laporan_Proyek_2_Haikal & Richard (1)_REVISED_V2.docx")
print(f"Done. Replaced {count} paragraphs.")
