import html, os

def esc(s): return html.escape(s)

def make_drawio(diagram_name, diagram_id, cells_xml, w=1600, h=1000):
    return f'''<mxfile host="app.diagrams.net"><diagram name="{diagram_name}" id="{diagram_id}"><mxGraphModel dx="1400" dy="900" grid="1" gridSize="10" guides="1" tooltips="1" connect="1" arrows="1" fold="1" page="1" pageScale="1" pageWidth="{w}" pageHeight="{h}"><root><mxCell id="0"/><mxCell id="1" parent="0"/>{cells_xml}</root></mxGraphModel></diagram></mxfile>'''

# ============ ERD DIAGRAM ============
def gen_erd():
    tables = [
        ("USERS", 50, 50, [
            ("id","BIGINT","PK"),("name","VARCHAR",""),("email","VARCHAR","UK"),
            ("role","ENUM",""),("phone","VARCHAR",""),("address","TEXT",""),
            ("password","VARCHAR",""),("email_verified_at","TIMESTAMP",""),
            ("remember_token","VARCHAR",""),("created_at","TIMESTAMP",""),("updated_at","TIMESTAMP","")
        ]),
        ("TRANSACTIONS", 400, 50, [
            ("id","BIGINT","PK"),("user_id","BIGINT","FK"),("service_id","BIGINT","FK"),
            ("customer_name","VARCHAR",""),("customer_phone","VARCHAR",""),
            ("items_data","JSON",""),("qty","INT",""),("total_price","INT",""),
            ("snap_token","VARCHAR",""),("type","ENUM",""),("address","TEXT",""),
            ("status","ENUM",""),("estimated_done_at","DATETIME",""),
            ("payment_method","VARCHAR",""),("payment_status","VARCHAR",""),
            ("voucher_code","VARCHAR",""),("discount_amount","DECIMAL",""),
            ("created_at","TIMESTAMP",""),("updated_at","TIMESTAMP","")
        ]),
        ("SERVICES", 800, 50, [
            ("id","BIGINT","PK"),("name","VARCHAR",""),("price","INT",""),
            ("unit","VARCHAR",""),("created_at","TIMESTAMP",""),("updated_at","TIMESTAMP","")
        ]),
        ("USER_ADDRESSES", 50, 450, [
            ("id","BIGINT","PK"),("user_id","BIGINT","FK"),("label","VARCHAR",""),
            ("recipient","VARCHAR",""),("phone","VARCHAR",""),("address","TEXT",""),
            ("is_default","BOOLEAN",""),("created_at","TIMESTAMP",""),("updated_at","TIMESTAMP","")
        ]),
        ("REVIEWS", 400, 550, [
            ("id","BIGINT","PK"),("transaction_id","BIGINT","FK"),("user_id","BIGINT","FK"),
            ("rating","TINYINT",""),("comment","TEXT",""),
            ("created_at","TIMESTAMP",""),("updated_at","TIMESTAMP","")
        ]),
        ("VOUCHERS", 800, 350, [
            ("id","BIGINT","PK"),("code","VARCHAR","UK"),("discount_type","ENUM",""),
            ("discount_value","INT",""),("min_order","INT",""),("max_discount","INT",""),
            ("quota","INT",""),("used_count","INT",""),("valid_from","DATE",""),
            ("valid_until","DATE",""),("is_active","BOOLEAN",""),
            ("created_at","TIMESTAMP",""),("updated_at","TIMESTAMP","")
        ]),
        ("NOTIFICATIONS", 800, 700, [
            ("id","UUID","PK"),("type","VARCHAR",""),("notifiable_type","VARCHAR",""),
            ("notifiable_id","BIGINT",""),("data","TEXT",""),("read_at","TIMESTAMP",""),
            ("created_at","TIMESTAMP",""),("updated_at","TIMESTAMP","")
        ]),
    ]
    
    cells = []
    cid = 10
    table_ids = {}
    
    for tname, tx, ty, cols in tables:
        rh = 26
        th = 30 + len(cols) * rh
        tw = 280 if tname == "TRANSACTIONS" else 240
        
        # Table container
        cells.append(f'<mxCell id="{cid}" value="{tname}" style="shape=table;startSize=30;container=1;collapsible=0;childLayout=tableLayout;fixedRows=1;rowLines=1;fontStyle=1;align=center;resizeLast=1;fontSize=13;fillColor=#dae8fc;strokeColor=#6c8ebf;" vertex="1" parent="1"><mxGeometry x="{tx}" y="{ty}" width="{tw}" height="{th}" as="geometry"/></mxCell>')
        table_ids[tname] = cid
        pid = cid
        cid += 1
        
        for col_name, col_type, col_key in cols:
            key_label = f" ({col_key})" if col_key else ""
            bg = "#fff2cc" if col_key == "PK" else ("#e1d5e7" if col_key == "FK" else "#ffffff")
            # Row
            cells.append(f'<mxCell id="{cid}" value="" style="shape=tableRow;horizontal=0;startSize=0;swimlaneHead=0;swimlaneBody=0;fillColor=none;collapsible=0;dropTarget=0;points=[[0,0.5],[1,0.5]];portConstraint=eastwest;fontSize=11;" vertex="1" parent="{pid}"><mxGeometry y="{30 + (cid - pid - 1) * rh}" width="{tw}" height="{rh}" as="geometry"/></mxCell>')
            rid = cid; cid += 1
            # Col name
            cells.append(f'<mxCell id="{cid}" value="{esc(col_name)}{esc(key_label)}" style="shape=partialRectangle;connectable=0;fillColor={bg};top=0;left=0;bottom=0;right=0;fontStyle=0;overflow=hidden;fontSize=11;align=left;spacingLeft=6;" vertex="1" parent="{rid}"><mxGeometry width="{tw//2}" height="{rh}" as="geometry"/></mxCell>')
            cid += 1
            # Col type
            cells.append(f'<mxCell id="{cid}" value="{esc(col_type)}" style="shape=partialRectangle;connectable=0;fillColor={bg};top=0;left=0;bottom=0;right=0;overflow=hidden;fontSize=11;align=left;spacingLeft=6;" vertex="1" parent="{rid}"><mxGeometry x="{tw//2}" width="{tw - tw//2}" height="{rh}" as="geometry"/></mxCell>')
            cid += 1
    
    # Relationships
    rels = [
        ("USERS","TRANSACTIONS","1","*","user_id"),
        ("SERVICES","TRANSACTIONS","1","*","service_id"),
        ("USERS","USER_ADDRESSES","1","*","user_id"),
        ("TRANSACTIONS","REVIEWS","1","1","transaction_id"),
        ("USERS","REVIEWS","1","*","user_id"),
        ("USERS","NOTIFICATIONS","1","*","notifiable_id"),
    ]
    for src, tgt, card_s, card_t, label in rels:
        s = f'endArrow=ERmany;startArrow=ERmandOne;' if card_t == '*' else f'endArrow=ERone;startArrow=ERmandOne;'
        cells.append(f'<mxCell id="{cid}" value="{esc(label)}" style="{s}endFill=0;startFill=0;html=1;rounded=1;exitX=1;exitY=0.5;exitDx=0;exitDy=0;fontSize=9;" edge="1" parent="1" source="{table_ids[src]}" target="{table_ids[tgt]}"><mxGeometry relative="1" as="geometry"/></mxCell>')
        cid += 1
    
    return make_drawio("ERD", "erd-laundry", "\n".join(cells), 1200, 1000)

# ============ USE CASE DIAGRAM ============
def gen_usecase():
    cells = []
    cid = 10
    
    # System boundary
    cells.append(f'<mxCell id="{cid}" value="Sistem Informasi Laundry" style="shape=umlFrame;whiteSpace=wrap;html=1;width=220;height=30;boundedLbl=1;verticalAlign=top;align=left;spacingLeft=10;fontStyle=1;fontSize=14;" vertex="1" parent="1"><mxGeometry x="220" y="30" width="780" height="760" as="geometry"/></mxCell>')
    cid += 1
    
    # Actors
    actors = {"Pelanggan": (60, 280, cid), "Administrator": (60, 620, cid+1)}
    for name, (ax, ay, aid) in actors.items():
        cells.append(f'<mxCell id="{aid}" value="{name}" style="shape=umlActor;verticalLabelPosition=bottom;verticalAlign=top;html=1;outlineConnect=0;fontSize=12;fontStyle=1;" vertex="1" parent="1"><mxGeometry x="{ax}" y="{ay}" width="40" height="80" as="geometry"/></mxCell>')
    cid += 2
    
    # Use cases: (name, x, y, color)
    B = "fillColor=#dae8fc;strokeColor=#6c8ebf"
    Y = "fillColor=#fff2cc;strokeColor=#d6b656;fontStyle=1"
    G = "fillColor=#d5e8d4;strokeColor=#82b366"
    P = "fillColor=#e1d5e7;strokeColor=#9673a6"
    R = "fillColor=#f8cecc;strokeColor=#b85450"
    
    ucs = [
        ("Login",280,60,B),("Register",280,130,B),("Kelola Alamat",280,200,B),
        ("Buat Pesanan",280,280,Y),("Batalkan Pesanan",280,360,B),
        ("Tracking Pesanan",280,430,B),("Lihat Riwayat\nPesanan",280,500,B),
        ("Pilih Layanan",530,200,G),("Input Data\nPelanggan",530,280,G),
        ("Pilih Metode\nPembayaran",530,360,G),
        ("Gunakan Voucher",780,200,P),("Bayar via Midtrans",780,280,P),
        ("Download\nInvoice PDF",780,360,P),("Beri Review",780,440,P),
        ("Konfirmasi\nPembayaran Tunai",280,580,R),("Export Laporan\nExcel",280,660,R),
        ("Kelola Voucher",280,740,R),("Lihat Dashboard",530,620,R),
        ("Update Status\nCucian",530,710,R),("Kirim Notifikasi",780,710,G),
    ]
    
    uc_ids = {}
    for name, ux, uy, style in ucs:
        # Uniform width for better alignment "selaras"
        w = 150 
        cells.append(f'<mxCell id="{cid}" value="{esc(name)}" style="ellipse;whiteSpace=wrap;html=1;fontSize=12;{style};" vertex="1" parent="1"><mxGeometry x="{ux}" y="{uy}" width="{w}" height="55" as="geometry"/></mxCell>')
        uc_ids[name] = cid
        cid += 1
    
    # Actor connections (solid lines)
    p_id = actors["Pelanggan"][2]
    a_id = actors["Administrator"][2]
    
    p_ucs = ["Login","Register","Kelola Alamat","Buat Pesanan","Batalkan Pesanan","Tracking Pesanan","Lihat Riwayat\nPesanan"]
    a_ucs = ["Login","Konfirmasi\nPembayaran Tunai","Export Laporan\nExcel","Kelola Voucher","Lihat Dashboard","Update Status\nCucian"]
    
    for uc in p_ucs:
        cells.append(f'<mxCell id="{cid}" style="endArrow=none;html=1;strokeWidth=1.5;strokeColor=#333333;" edge="1" parent="1" source="{p_id}" target="{uc_ids[uc]}"><mxGeometry relative="1" as="geometry"/></mxCell>')
        cid += 1
    for uc in a_ucs:
        cells.append(f'<mxCell id="{cid}" style="endArrow=none;html=1;strokeWidth=1.5;strokeColor=#333333;" edge="1" parent="1" source="{a_id}" target="{uc_ids[uc]}"><mxGeometry relative="1" as="geometry"/></mxCell>')
        cid += 1
    
    # Include/Extend (dashed)
    def add_rel(src, tgt, label):
        nonlocal cid
        cells.append(f'<mxCell id="{cid}" style="endArrow=open;html=1;dashed=1;endFill=0;strokeColor=#333333;" edge="1" parent="1" source="{uc_ids[src]}" target="{uc_ids[tgt]}"><mxGeometry relative="1" as="geometry"/></mxCell>')
        cid += 1
        # Added labelBackgroundColor=#ffffff so text is readable over lines
        cells.append(f'<mxCell id="{cid}" value="{esc(label)}" style="edgeLabel;html=1;fontSize=10;fontColor=#000000;labelBackgroundColor=#ffffff;" vertex="1" connectable="0" parent="{cid-1}"><mxGeometry relative="1" as="geometry"><mxPoint y="-10" as="offset"/></mxGeometry></mxCell>')
        cid += 1
    
    add_rel("Buat Pesanan","Pilih Layanan","<<include>>")
    add_rel("Buat Pesanan","Input Data\nPelanggan","<<include>>")
    add_rel("Buat Pesanan","Pilih Metode\nPembayaran","<<include>>")
    add_rel("Update Status\nCucian","Kirim Notifikasi","<<include>>")
    add_rel("Gunakan Voucher","Buat Pesanan","<<extend>>")
    add_rel("Bayar via Midtrans","Buat Pesanan","<<extend>>")
    add_rel("Download\nInvoice PDF","Tracking Pesanan","<<extend>>")
    add_rel("Beri Review","Lihat Riwayat\nPesanan","<<extend>>")
    
    return make_drawio("Use Case", "uc-laundry", "\n".join(cells), 1100, 830)

# Generate files
docs = os.path.dirname(os.path.abspath(__file__))
with open(os.path.join(docs, "erd_diagram.drawio"), "w", encoding="utf-8") as f:
    f.write(gen_erd())
with open(os.path.join(docs, "use_case_diagram_v2.drawio"), "w", encoding="utf-8") as f:
    f.write(gen_usecase())

print("Done! Files created:")
print("  - erd_diagram.drawio")
print("  - use_case_diagram_v2.drawio")
