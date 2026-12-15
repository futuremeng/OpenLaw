#!/usr/bin/env python3
# 药监法规 Lean 化·语料层构建器（corpus/drug-reg-lean 唯一代码路径）。
# 阶段二增量：① 遗留五项（三条例补采 ①b / mineru OCR 两件 ①c / 炮制 272 品种展开 ①d /
# 进口办法文号 ①e / 26 处悬空引用回溯归属 ①a）。③ 直属单位与 C 层见 prov2/ 工件。
#
# 输入（一次采买的采集工件，均在仓库外）：
#   $OPENLAW_DATA   姊妹仓 OpenLawData（docx/ 官方原文 + db/openlaw.db 台账条文），默认 ../OpenLawData
#   /tmp/drug       采集暂存（cde/ 指导原则 20 件文本、prov/ 五省页面与附件、
#                   nmpa_gz_meta.json / nmpa_urlmap.json 规章留证元数据）
# 复跑：python3 scripts/build_drug_corpus.py && python3 scripts/check_drug_corpus.py
# 采集方法与来源 URL 逐件记录在 corpus/drug-reg-lean/documents.jsonl。
# 输出: OpenLaw/corpus/drug-reg-lean/{documents.jsonl, articles.jsonl, xrefs.jsonl, manifest.json, checks/}
import json, re, os, sqlite3, zipfile, hashlib, subprocess, datetime, sys

OPENLAW = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
DATA = os.environ.get('OPENLAW_DATA') or os.path.join(os.path.dirname(OPENLAW), 'OpenLawData')
OUT = os.path.join(OPENLAW, "corpus", "drug-reg-lean")
FETCH_DATE = "2026-12-10"

# ---------- 中文数字 ----------
CN = {'零':0,'一':1,'二':2,'三':3,'四':4,'五':5,'六':6,'七':7,'八':8,'九':9}
CNW = {'十':10,'百':100,'千':1000}
def cn2int(s):
    s = s.replace('零','零')
    total, num = 0, 0
    for ch in s:
        if ch in CN: num = CN[ch]
        elif ch in CNW:
            w = CNW[ch]
            if num == 0: num = 1
            if w == 1000: total = (total + num) * w; num = 0
            else: total += num * w; num = 0
    return total + num

ART_RE = re.compile(r'第([一二三四五六七八九十百零千]+)条')
def art_index(no):
    m = ART_RE.fullmatch(no) or ART_RE.search(no)
    return cn2int(m.group(1)) if m else None

# ---------- 条/款/目 切分 ----------
def split_articles(text):
    """返回 [(article_no, body)]，按正文段落行首的 第X条 切分。"""
    text = text.replace('\r','')
    lines = text.split('\n')
    arts, cur_no, cur = [], None, []
    head = re.compile(r'^\s*(第[一二三四五六七八九十百零千]+条)')
    for ln in lines:
        m = head.match(ln)
        if m:
            if cur_no: arts.append((cur_no, '\n'.join(cur).strip()))
            cur_no = m.group(1)
            rest = ln[m.end():].lstrip('\u3000 　')
            cur = [rest] if rest.strip() else []
        elif cur_no:
            cur.append(ln)
    if cur_no: arts.append((cur_no, '\n'.join(cur).strip()))
    return arts

PARA_BREAK = re.compile(r'\n\s*\n|\n')
ITEM_LINE = re.compile(r'^[（(][一二三四五六七八九十]{1,3}[）)]|^[0-9]{1,2}[.、．]')
ITEM_MARK = re.compile(r'[（(][一二三四五六七八九十]{1,3}[）)]|(?:(?:^|\n)[0-9]{1,2}[.、．])')
def split_paragraphs(body):
    """款按段落切分；行首 项 标记的行归入前款（款无编号，项附于款）。"""
    paras = []
    for ln in body.split('\n'):
        s = ln.strip(' \u3000\t')
        if not s: continue
        if paras and ITEM_LINE.match(s):
            paras[-1] = paras[-1] + '\n' + s
        else:
            paras.append(s)
    return paras

def split_items(para):
    """款内 项/目：（一）… 或 1.… 起始段（半/全角括号均可）。≥2 个标记才视为列举；
    紧跟在 第 字后的 （X） 是 第（X）项 引用而非真项，跳过。"""
    marks = list(ITEM_MARK.finditer(para))
    real = [m for m in marks if para[max(0, m.start()-1):m.start()] != '第']
    if len(real) < 2: return None
    items = []
    for i, m in enumerate(real):
        start = m.start()
        end = real[i+1].start() if i+1 < len(real) else len(para)
        seg = para[start:end].strip(' \u3000\t')
        mk = m.group(0).strip(' \u3000\t')
        items.append({'item_no': mk, 'item_index': len(items)+1, 'text': seg[len(mk):].strip(' \u3000\t')})
    return items or None

DUP_WARNINGS = []
def build_articles(doc_id, text, has_articles=True):
    arts = split_articles(text)
    out = []
    seen = {}
    for i, (no, body) in enumerate(arts, 1):
        idx = art_index(no)
        k = seen.get(no, 0) + 1
        seen[no] = k
        a_id = f"{doc_id}#A{idx if idx else i:03d}" + (f".{k}" if k > 1 else "")
        if k > 1: DUP_WARNINGS.append(f"{doc_id}: {no} 出现第 {k} 次（order {i}）")
        paras = split_paragraphs(body) if has_articles else [body]
        pobjs = []
        for pi, ptext in enumerate(paras, 1):
            items = split_items(ptext) if has_articles else None
            pobjs.append({'p_index': pi, 'text': ptext, **({'items': items} if items else {})})
        out.append({'art_id': a_id, 'doc_id': doc_id, 'article_no': no, 'art_index': idx,
                    'order': i, 'text': body, 'paragraphs': pobjs})
    return out

# ---------- 省级页面 HTML → 文本 ----------
def html_to_text(src):
    src = re.sub(r'<script[\s\S]*?</script>', '', src, flags=re.I)
    src = re.sub(r'<style[\s\S]*?</style>', '', src, flags=re.I)
    src = re.sub(r'<br\s*/?>', '\n', src, flags=re.I)
    src = re.sub(r'</(p|div|li|h[1-6]|tr|title)>', '\n', src, flags=re.I)
    txt = re.sub(r'<[^>]+>', '', src)
    import html as H
    txt = H.unescape(txt)
    txt = '\n'.join(l.strip() for l in txt.split('\n'))
    txt = re.sub(r'\n{3,}', '\n\n', txt)
    return txt.strip()

def cut_body(txt, start_marks, end_marks):
    s = None; pri = None
    for pi, m in enumerate(start_marks):
        i = txt.find(m)
        if i >= 0 and (s is None or i < s or (i == s and pi < pri)):
            s = i; pri = pi
    if s is None: return txt
    e = None
    for m in end_marks:
        i = txt.find(m, s)
        if i >= 0 and (e is None or i < e): e = i
    return txt[s:e].strip() if e else txt[s:].strip()

START = ['省局各处室','各设区市','各省辖市','各地级以上市','各市（州','省局机关','机关各处室','各直属单位','省局有关处室','现将','为贯彻','根据','为了','第一条','一、']
ENDS = ['【关闭本页】','扫一扫在手机打开','网站地图','版权所有','打印本页','上一条','关闭窗口','【打印】','关闭】']

def docx_text(src):
    """src 为路径或 bytes（阶段二：压缩包内 docx 直接展开）。"""
    import io as _io
    z = zipfile.ZipFile(_io.BytesIO(src) if isinstance(src, (bytes, bytearray)) else open(src, 'rb'))
    xml = z.read('word/document.xml').decode('utf-8')
    paras = re.findall(r'<w:p[ >].*?</w:p>', xml, re.S)
    out = []
    for p in paras:
        t = ''.join(re.findall(r'<w:t[^>]*>([^<]*)</w:t>', p))
        if t.strip(): out.append(t.strip())
    return '\n'.join(out)

def sha256_bytes(b): return hashlib.sha256(b).hexdigest()
def sha256_str(s): return hashlib.sha256(s.encode('utf-8')).hexdigest()

# ================= 1. flk 两部法律 + 两部条例 =================
laws = []
for doc_id, path, title, pub, eff, exp, validity, url in [
    ('ypfl-2019', 'docx/flk_e8737680fab6_20190826.docx', '中华人民共和国药品管理法', '2019-08-26', '2019-12-01', None, '现行有效',
     'https://flk.npc.gov.cn/detail?id=ff8080816f3cbb3c016f46242d6127ed'),
    ('ypmfl-2019', 'docx/flk_b2a563000a41_20190629.docx', '中华人民共和国疫苗管理法', '2019-06-29', '2019-12-01', None, '现行有效',
     'https://flk.npc.gov.cn/detail?id=(flk_b2a563000a41)'),
    ('ypstl-2002', 'docx/flk_be36947e4530_20190302.docx', '中华人民共和国药品管理法实施条例', '2019-03-02', '2019-03-02', '2026-01-16', '已修改（2026-01-16 修订版施行）',
     'https://flk.npc.gov.cn/detail?id=(flk_be36947e4530)'),
    ('ypstl-2026', 'docx/flk_be36947e4530_20260116.docx', '中华人民共和国药品管理法实施条例', '2026-01-16', '2026-05-15', None, '现行有效',
     'https://flk.npc.gov.cn/detail?id=(flk_be36947e4530)'),
    # ---- 阶段二 ①b：三件行政法规补采（现行版，flk 官方 docx 存量） ----
    ('jlqx-2024', 'docx/flk_1d031ea1d868_20241206.docx', '医疗器械监督管理条例', '2020-12-21', '2021-06-01', None, '现行有效',
     'https://flk.npc.gov.cn/detail?id=(flk_1d031ea1d868)'),
    ('mjyl-2024', 'docx/flk_c1180e3e9111_20241206.docx', '麻醉药品和精神药品管理条例', '2005-08-03', '2005-11-01', None, '现行有效',
     'https://flk.npc.gov.cn/detail?id=(flk_c1180e3e9111)'),
    ('hzstl-2020', 'docx/flk_017689fba56c_20200616.docx', '化妆品监督管理条例', '2020-01-03', '2021-01-01', None, '现行有效',
     'https://flk.npc.gov.cn/detail?id=(flk_017689fba56c)'),
]:
    raw = open(os.path.join(DATA, path), 'rb').read()
    text = docx_text(os.path.join(DATA, path))
    laws.append({
        'doc_id': doc_id, 'title': title, 'doc_no': {
            'ypfl-2019': '主席令第三十一号', 'ypmfl-2019': '主席令第三十一号',
            'ypstl-2002': '国务院令第360号（2019-03-02 国务院令第709号修订）',
            'ypstl-2026': '国务院令（2026 修订）',
            'jlqx-2024': '国务院令第276号公布（2014 修订，2017-05-04、2024-12-06 两次修订）',
            'mjyl-2024': '国务院令第442号（2016-02-06、2024-12-06 两次修订）',
            'hzstl-2020': '国务院令第727号'}[doc_id],
        'level': '法律' if doc_id.startswith('yp') and 'stl' not in doc_id else '行政法规',
        'issuer': '全国人民代表大会常务委员会' if doc_id.startswith(('ypfl','ypmfl')) else '国务院',
        'publish_date': pub, 'effective_date': eff, 'expire_date': exp, 'validity': validity,
        'source_url': url, 'retrieved_at': FETCH_DATE,
        'retrieval': 'flk.npc.gov.cn 批量下载 docx（站内官方原文，本地存量 OpenLawData/docx/）',
        'source_sha256': sha256_bytes(raw), 'source_file': path,
        'openlaw_law_id': {'jlqx-2024': 'flk_1d031ea1d868', 'mjyl-2024': 'flk_c1180e3e9111',
                           'hzstl-2020': 'flk_017689fba56c'}.get(doc_id),
    })
    laws[-1]['_text'] = text

# ================= 2. 部门规章（29 件，OpenLaw 库内条文级文本） =================
db = sqlite3.connect(os.path.join(DATA, 'db', 'openlaw.db'))
gzmeta = json.load(open('/tmp/drug/prov/nmpa_gz_meta.json'))
urlmap = json.load(open('/tmp/drug/prov/nmpa_urlmap.json'))
RULE_IDS = [
    ('nmpa_64f22ae9da482bb6','药品注册管理办法','2020-07-01','国家市场监督管理总局令第27号'),
    ('nmpa_1528e392f5401014','药品生产监督管理办法','2020-07-01','国家市场监督管理总局令第28号'),
    ('nmpa_5ed51048bf2e3bff','药品经营和使用质量监督管理办法','2024-01-01','国家市场监督管理总局令第84号'),
    ('nmpa_d682843d35799613','医疗器械注册与备案管理办法','2021-10-01','国家市场监督管理总局令第47号'),
    ('nmpa_0e2f15a9da2e3bab','体外诊断试剂注册与备案管理办法','2021-10-01','国家市场监督管理总局令第48号'),
    ('nmpa_05faaaa77ab2a47b','医疗器械生产监督管理办法','2022-05-01','国家市场监督管理总局令第53号'),
    ('nmpa_0a75859763e733e1','医疗器械经营监督管理办法','2022-05-01','国家市场监督管理总局令第54号'),
    ('nmpa_827b6e2ec3ef2ea2','医疗器械使用质量监督管理办法','2016-02-01','国家食品药品监督管理总局令第18号'),
    ('nmpa_9b969069c983b422','药品不良反应报告和监测管理办法','2011-07-01','卫生部令第81号'),
    ('nmpa_0bed1600656889be','医疗器械不良事件监测和再评价管理办法','2019-01-01','国家市场监督管理总局 国家卫生健康委员会令第1号'),
    ('nmpa_a9eb93a79047a743','药品医疗器械飞行检查办法','2015-09-01','国家食品药品监督管理总局令第14号'),
    ('nmpa_572d2b08ea4b3f6e','药品说明书和标签管理规定','2006-06-01','国家食品药品监督管理局令第24号'),
    ('nmpa_8b13081c3b1db710','医疗器械说明书和标签管理规定','2014-10-01','国家食品药品监督管理总局令第6号'),
    ('nmpa_b1e4e863c4d3e7c2','药品进口管理办法','2004-01-01','国家食品药品监督管理局 海关总署令第4号（2003-08-18 公布；gov.cn 原文沿革核对 2026-12-10）'),
    ('nmpa_f9e7e1a203631643','医疗器械召回管理办法','2017-05-01','国家食品药品监督管理总局令第29号'),
    ('nmpa_3b2dd4fa7815a3e1','药品网络销售监督管理办法','2022-12-01','国家市场监督管理总局令第58号'),
    ('nmpa_18aeb9aa13e745cf','医疗器械网络销售监督管理办法','2018-03-01','国家食品药品监督管理总局令第38号'),
    ('nmpa_07851cef6dbf0bf0','化妆品生产经营监督管理办法','2022-01-01','国家市场监督管理总局令第46号'),
    ('nmpa_0ed179dc9ba1f309','化妆品注册备案管理办法','2021-05-01','国家市场监督管理总局令第35号'),
    ('nmpa_dcac62acccf92c37','医疗器械分类规则','2015-07-01','国家食品药品监督管理总局令第15号'),
    ('nmpa_35820098dae225cd','医疗器械标准管理办法','2017-07-01','国家食品药品监督管理总局令第33号'),
    ('nmpa_849442b3ec217845','药品生产质量管理规范（2010年修订）','2011-03-01','卫生部令第79号'),
    ('nmpa_d612e0c0726f62d3','药品经营质量管理规范','2016-07-13','国家食品药品监督管理总局令第28号'),
    ('nmpa_420eaf67b1aeeba2','互联网药品信息服务管理办法','2017-11-03','国家食品药品监督管理总局令第26号'),
    ('nmpa_2bd3f355d15a4974','药品类易制毒化学品管理办法','2010-05-01','卫生部令第72号'),
    ('nmpa_31dae5406a51ebd9','医疗器械通用名称命名规则','2016-04-01','国家食品药品监督管理总局令第19号'),
    ('nmpa_68acffbed1f6e0a3','国家食品药品监督管理局药品特别审批程序','2005-11-18','国家食品药品监督管理局令第21号'),
    ('govcn_7d8c6b46703f','医疗器械临床使用管理办法','2021-03-01','国家卫生健康委员会令第8号'),
]
# 修正施行日期为库内版本链当日值（以库为准）
rules = []
for law_id, name, eff_fallback, wenhao in RULE_IDS:
    row = db.execute("""SELECT lv.version_id, lv.effective_date FROM law l JOIN law_version lv ON lv.law_id=l.law_id
                        WHERE l.law_id=? ORDER BY lv.effective_date DESC LIMIT 1""", (law_id,)).fetchone()
    vid, eff = row
    arts = db.execute("""SELECT article_no, content FROM article WHERE version_id=? ORDER BY rowid""", (vid,)).fetchall()
    slug = law_id.split('_',1)[1]
    text = '\n'.join(c for _, c in arts)
    # 统一：每条以 第X条 开头
    fixed = []
    for no, c in arts:
        c = c.strip()
        if not re.match(r'^第[一二三四五六七八九十百零千]+条', c):
            c = no + '　' + c
        fixed.append(c)
    text = '\n'.join(fixed)
    url = urlmap.get(slug, {}).get('url') or gzmeta.get(slug, {}).get('url')
    if not url:
        u = db.execute("SELECT d.source_url FROM document d JOIN law_version lv2 ON lv2.doc_id=d.doc_id WHERE lv2.law_id=?", (law_id,)).fetchone()
        url = u[0] if u and u[0] else None
    rules.append({
        'doc_id': 'gz-' + slug[:12], 'title': name, 'doc_no': wenhao, 'level': '部门规章',
        'issuer': '国家药品监督管理局（含原食药监总局/卫生部令沿革）',
        'publish_date': None, 'effective_date': eff, 'expire_date': None, 'validity': '现行有效',
        'source_url': url, 'retrieved_at': '2026-12-08/09（OpenLaw nbmgzh 通道 BrowserOS 实采）+ 2026-12-10 核对',
        'retrieval': 'OpenLawData 库内条文级文本（nbmgzh/govcn 通道，留证 incoming/nmpa/nbmgzh/%s.html.gz）' % slug,
        'source_sha256': None, 'openlaw_law_id': law_id, 'version_id': vid,
        '_text': text,
    })

# ================= 3. CDE 指导原则 20 件 =================
cde = []
report = json.load(open('/tmp/drug/cde/fetch20_report.json'))
for g in report:
    code = g['idCODE']
    tf = '/tmp/drug/cde/text/%s.txt' % code
    if not os.path.exists(tf):
        import glob
        cand = glob.glob('/tmp/drug/cde/text/%s*' % code[:8])
        tf = cand[0] if cand else None
    text = open(tf).read() if tf else ''
    # ---- 阶段二 ①c：mineru OCR 全文替换（扫描/图文混排件，工件 /tmp/drug/cde/ocr/） ----
    ocr = '/tmp/drug/cde/ocr/%s.md' % code[:8]
    ocr_note = None
    if os.path.exists(ocr) and os.path.getsize(ocr) > 1000:
        md = open(ocr).read()
        md = re.sub(r'(?m)^\s*!?\[[^\]]*\]\([^)]*\)\s*$', '', md)   # 去图片链接行
        md = re.sub(r'(?m)^#{1,6}\s*', '', md)                       # 去标题记号
        md = md.replace('**', '').replace('__', '')
        md = re.sub(r'\n{3,}', '\n\n', md).strip()
        # 完整性判据：含 ≥2 个 一、/二、… 节标题且非空短；OCR 文本层更干净（无页码噪声），
        # 不以字节长度论优劣。
        if len(md) > 800 and len(re.findall(r'(?m)^[一二三四五六七八九十]、', md)) >= 2:
            text = md
            ocr_note = '阶段二：mineru OCR 全文（dual3090 解析 parser 4.4.0+narrative，Markdown 转纯文本，替换 PDF 部分文本层）'
    att = g['attachments'][0] if g['attachments'] else {}
    partial = len(text) < 4000 and att.get('bytes',0) > 100000
    cde.append({
        'doc_id': 'cde-' + code[:8], 'title': g['title'], 'doc_no': None,
        'level': '指导原则', 'issuer': '国家药监局药审中心（CDE）',
        'publish_date': '%s-%s-%s' % (g['issueDate'][:4], g['issueDate'][4:6], g['issueDate'][6:8]),
        'effective_date': None, 'expire_date': None,
        'validity': g['revision'],
        'note': ocr_note or ('图文混排 PDF，文本层部分缺失，OCR 遗留阶段二' if partial else None),
        'source_url': g['detail_url'], 'retrieved_at': FETCH_DATE,
        'retrieval': 'cde.org.cn 指导原则专栏 API + 附件直下（PDF/doc）' + ('；mineru OCR（阶段二 ①c）' if ocr_note else ''),
        'source_sha256': sha256_bytes(open(att['path'],'rb').read()) if att.get('path') and os.path.exists(att.get('path','')) else None,
        'source_file': att.get('path','').replace('/tmp/drug/cde/',''),
        '_text': text,
    })

# ---------- 附件提取 ----------
ATT_DIR = '/tmp/drug/prov/att'
def extract_att(path):
    ext = path.lower()
    if '.docx' in ext or _is_zip_docx(path):
        try: return docx_text(path)
        except Exception:
            # 实为 WPS/Word 老式 .doc 改了扩展名 → textutil 转换
            import subprocess as SP
            r = SP.run(['textutil','-convert','txt','-stdout',path],capture_output=True)
            if r.returncode==0: return r.stdout.decode('utf-8','replace')
            return ''
    if '.pdf' in ext or path.endswith('.bin') and _looks_pdf(path):
        import pymupdf
        return '\n'.join(p.get_text() for p in pymupdf.open(path))
    if '.xlsx' in ext or _is_xlsx(path):
        return xlsx_text(path)
    if path.endswith('.bin'):
        if _is_xlsx(path): return xlsx_text(path)
    return ''
def _is_zip_docx(p):
    try:
        z = zipfile.ZipFile(p); return 'word/document.xml' in z.namelist()
    except Exception: return False
def _is_xlsx(p):
    try:
        z = zipfile.ZipFile(p); return any(n.startswith('xl/worksheets/') for n in z.namelist())
    except Exception: return False
def _looks_pdf(p):
    try:
        with open(p,'rb') as f: return f.read(5) == b'%PDF-'
    except Exception: return False
def xlsx_text(path):
    z = zipfile.ZipFile(path)
    import html as H
    try:
        ss = z.read('xl/sharedStrings.xml').decode('utf-8')
        strings = [H.unescape(''.join(re.findall(r'<t[^>]*>([^<]*)</t>', si))) for si in re.findall(r'<si>([\s\S]*?)</si>', ss)]
    except KeyError:
        strings = []
    out = []
    for name in sorted(n for n in z.namelist() if n.startswith('xl/worksheets/sheet')):
        xml = z.read(name).decode('utf-8')
        rows = []
        for row in re.findall(r'<row[^>]*>([\s\S]*?)</row>', xml):
            cells = []
            for c in re.findall(r'<c[^>]*?(?: t="(\w+)")?[^>]*>(?:<v>([^<]*)</v>)?', row):
                pass
            for m in re.finditer(r'<c[^>]*?(?:t="(\w+)")?[^>]*>(?:[\s\S]*?<v>([^<]*)</v>)?', row):
                t, v = m.group(1), m.group(2)
                if v is None: continue
                cells.append(strings[int(v)] if t == 's' else v)
            if cells: rows.append(' | '.join(cells))
        out.extend(rows)
    return '\n'.join(out)

ATT_BY_DOC = {
    'sj-gd-01': ['gd_gd_广东零售'], 'sj-gd-02': ['gd_gd_广东港澳药械申报指南'],
    'sj-gd-03': ['gd_gd_广东中药材饮片标准'], 'sj-sd-01': ['sd_sd_山东省药品监督管理局关于印发山东省药品医'],
    'sj-sd-03': ['sd_sd_山东省药品监督管理局关于印发《山东省医疗器'], 'sj-sc-01': ['sc_sc_川渝裁量基准'],
    'sj-sc-02': ['sc_sc_川上市后变更细则'], 'sj-sc-03': ['sc_sc_川征求意见'],
    'sj-sc-04': ['sc_sc_川麻精药品监管通知'], 'sj-zj-01': ['zj_zj_裁量基准管理办法'],
    'sj-zj-02': ['zj_zj_裁量征求意见'], 'sj-zj-04': ['zj_zj_炮制规范公示'],
}
def att_text_for(doc_id):
    pref = ATT_BY_DOC.get(doc_id, [])
    parts = []
    import glob as G
    for p in pref:
        for f in sorted(G.glob(os.path.join(ATT_DIR, p + '*'))):
            t = extract_att(f)
            if t.strip(): parts.append('【附件：%s】\n%s' % (os.path.basename(f), t))
    return '\n\n'.join(parts)

# ================= 4. 省级 20 件 =================
prov = []
def add_prov(prov_code, prov_name, n, title, url, date, issuer, wenhao, text, retrieval, sha=None, note=None):
    prov.append({
        'doc_id': 'sj-%s-%02d' % (prov_code, n), 'title': title, 'doc_no': wenhao,
        'level': '省级文件', 'issuer': issuer, 'publish_date': date, 'effective_date': None,
        'expire_date': None, 'validity': '现行有效' if '征求意见' not in title else '征求意见中',
        'source_url': url, 'retrieved_at': FETCH_DATE, 'retrieval': retrieval,
        'source_sha256': sha, 'note': note, '_text': text,
    })

# --- 江苏（4 件） ---
js = json.load(open('/tmp/drug/prov/detail/js_notices.json'))
ISS_J = '江苏省药品监督管理局'
js_docs = [
    ('js_xuuke', 1, '关于印发江苏省药品经营（批发）许可管理办法的通知', 'https://da.jiangsu.gov.cn/art/2025/12/9/art_84620_11689114.html', '2025-12-09', '苏药监规〔2025〕4号'),
    ('js_gmpjc', 2, '关于印发江苏省药品生产质量管理规范符合性检查工作程序的通知', 'https://da.jiangsu.gov.cn/art/2025/12/31/art_84620_11705503.html', '2025-12-31', '苏药监规〔2025〕6号'),
    ('js_helium', 3, '关于印发《江苏省医疗器械批发企业合规经营指引》的通知', 'https://da.jiangsu.gov.cn/art/2026/4/13/art_84617_11758629.html', '2026-04-13', '苏药监经营〔2026〕13号'),
    ('js_ckzs', 4, '关于印发江苏省医疗器械出口销售证明管理规定工作程序的通知', 'https://da.jiangsu.gov.cn/art/2026/5/6/art_84620_11766168.html', '2026-05-06', None),
]
att_texts = {}
for k in ['gmpjc','ckzs']:
    att_texts[k] = docx_text('/tmp/drug/prov/detail/js_%s_att.docx' % k)
import pymupdf
att_texts['xuuke'] = '\n'.join(pg.get_text() for pg in pymupdf.open('/tmp/drug/prov/detail/js_xuuke_att.pdf'))
for key, n, title, url, date, wenhao in js_docs:
    body = cut_body(js[key]['body'], ['省局各处室','各设区市'], ['【关闭本页】','扫一扫'])
    text = body
    ak = key[3:]
    if ak in att_texts:
        text = body + '\n\n【附件全文】' + att_texts[ak]
    add_prov('js', '江苏', n, title, url, date, ISS_J, wenhao, text,
             'da.jiangsu.gov.cn（BrowserOS 实采 innerText + 附件 docx/pdf 离线解析）')

# --- 广东（4 件） ---
gd_sel = json.load(open('/tmp/drug/prov/gd_sel.json'))
gd_files = {
    'https://mpa.gd.gov.cn/zwgk/gzwj/content/post_4962313.html': ('detail/gd_广东零售许可验收细则2026.html', 1, '广东省药品监督管理局关于印发《广东省药品监督管理局药品零售许可验收实施细则（2026年修订）》的通知'),
    'https://mpa.gd.gov.cn/zwgk/gzwj/content/post_4926703.html': ('detail/gd_广东港澳药械申报指南.html', 2, '广东省药品监督管理局 广东省卫生健康委员会关于发布广东省粤港澳大湾区内地九市进口港澳药品医疗器械申报指南的通知'),
    'https://mpa.gd.gov.cn/zwgk/gzwj/content/post_4924917.html': ('detail/gd_广东中药材饮片标准2026.html', 3, '广东省药品监督管理局关于发布《广东省中药材及饮片标准》2026年版的通告'),
    'https://mpa.gd.gov.cn/zwgk/gzwj/content/post_4922350.html': ('detail/gd_粤药盾通知.html', 4, '广东省药品监督管理局办公室关于在药品零售环节全面部署安装使用“粤药盾”系统的通知'),
}
for url, (path, n, title) in gd_files.items():
    raw = open('/tmp/drug/prov/'+path,'rb').read()
    txt = html_to_text(raw.decode('utf-8', errors='replace'))
    body = cut_body(txt, START, ENDS)
    att = att_text_for('sj-gd-%02d' % n)
    if att: body = body + '\n\n' + att
    add_prov('gd', '广东', n, title, url, gd_sel[url]['date'], '广东省药品监督管理局', None, body,
             'mpa.gd.gov.cn 工作文件栏目（curl 实采 + 附件离线解析）', sha256_bytes(raw))

# --- 山东（4 件） ---
sd_titles = {
    '山东省药品监督管理局关于印发山东省药品医疗器械化妆品行政处罚裁量基准的通知': (1, '2026-11-25', None),
    '山东省药品监督管理局 山东省卫生健康委员会 山东省医疗保障局关于印发山东省中药配方颗粒管理细则的通知': (2, '2026-10-15', None),
    '山东省药品监督管理局关于印发《山东省医疗器械出口销售证明管理实施细则》的通知': (3, '2026-04-30', None),
    '山东省药品监督管理局关于印发《山东省药品监督管理局药品生产检查实施办法》的通知': (4, '2026-01-19', None),
}
import glob
for path in glob.glob('/tmp/drug/prov/detail/sd_*.html'):
    raw = open(path,'rb').read()
    label = os.path.basename(path)[3:-5]
    txt = html_to_text(raw.decode('utf-8', errors='replace'))
    body = cut_body(txt, START, ENDS)
    # 找标题
    m = re.search(r'(山东省药品监督管理局[^<>]{4,60}(?:通知|细则|办法|基准))', body[:600])
    title = m.group(1) if m else label
    n, date, wenhao = sd_titles.get(title, (9, '', None))
    att = att_text_for('sj-sd-%02d' % n)
    if att: body = body + '\n\n' + att
    add_prov('sd', '山东', n, title, 'http://mpa.shandong.gov.cn/col/col292080/gfxwj/', date, '山东省药品监督管理局', wenhao, body,
             'mpa.shandong.gov.cn 规范性文件栏目（jpaas API 清单 + curl 实采详情 + 附件离线解析）', sha256_bytes(raw))

# --- 四川（4 件） ---
sc_files = [
    ('detail/sc_川渝裁量基准.html', 1, '重庆市药品监督管理局 四川省药品监督管理局关于印发《川渝药品行政处罚裁量基准（试行）》的通知', 'http://yjj.sc.gov.cn/scyjj/gztz/2026/1/22/0f2e43b241cf44349457442e8fa7c035.shtml', '2026-01-22', '川渝联合（川渝药品监督管理局）'),
    ('detail/sc_川上市后变更细则.html', 2, '四川省药品监督管理局关于印发《四川省药品上市后变更管理实施细则》的通知', 'https://yjj.sc.gov.cn/scyjj/xzgfxwj/2026/7/27/e61ab728079347b1bdb5fef20103a25c.shtml', '2026-07-27', '四川省药品监督管理局'),
    ('detail/sc_川征求意见.html', 3, '四川省药品监督管理局关于公开征求《四川省药品上市后变更管理实施细则（征求意见稿）》意见的通知', 'https://yjj.sc.gov.cn/scyjj/c103171/2026/1/9/084c490ebdc342458a25f06a4559dfc7.shtml', '2026-01-09', '四川省药品监督管理局'),
    ('detail/sc_川麻精药品监管通知.html', 4, '四川省药品监督管理局办公室关于加强麻精药品购用和放射性药品使用监督管理工作的通知', 'https://yjj.sc.gov.cn/scyjj/c103191/2025/6/11/3658782f59dc429db294ac15510fc94a.shtml', '2025-06-11', '四川省药品监督管理局办公室'),
]
for path, n, title, url, date, issuer in sc_files:
    raw = open('/tmp/drug/prov/'+path,'rb').read()
    txt = html_to_text(raw.decode('utf-8', errors='replace'))
    body = cut_body(txt, START, ENDS)
    v = '征求意见中' if '征求意见' in title else '现行有效'
    att = att_text_for('sj-sc-%02d' % n)
    if att: body = body + '\n\n' + att
    prov.append({
        'doc_id': 'sj-sc-%02d' % n, 'title': title, 'doc_no': None, 'level': '省级文件',
        'issuer': issuer, 'publish_date': date, 'effective_date': None, 'expire_date': None,
        'validity': v, 'source_url': url, 'retrieved_at': FETCH_DATE,
        'retrieval': 'yjj.sc.gov.cn（curl 实采 + 附件离线解析）', 'source_sha256': sha256_bytes(raw), 'note': None, '_text': body,
    })

# --- 浙江（4 件） ---
zj_sel = json.load(open('/tmp/drug/prov/zj_sel.json'))
zj_files = [
    ('detail/zj_裁量基准管理办法.html', 1, '浙江省市场监督管理局 浙江省药品监督管理局关于印发《浙江省市场监督管理行政处罚裁量基准管理办法》的通知', 'https://mpa.zj.gov.cn/art/2024/11/28/art_1228989345_58938800.html', '2024-11-28', '浙江省市场监督管理局 浙江省药品监督管理局'),
    ('detail/zj_裁量征求意见.html', 2, '关于公开征求《浙江省市场监管（药监）系统重点领域行政处罚事项裁量基准（征求意见稿）》意见的通知', zj_sel['裁量征求意见']['url'], '2026-11-16', '浙江省药品监督管理局'),
    ('detail/zj_风险控制通告.html', 3, '浙江省药品监督管理局关于采取风险控制措施的通告（2026年7号）', zj_sel['风险控制']['url'], '2026', '浙江省药品监督管理局'),
    ('detail/zj_炮制规范公示.html', 4, '浙江省药品监督管理局关于《浙江省中药炮制规范》修订品种（第三批）的公示', zj_sel['炮制']['url'], '2026', '浙江省药品监督管理局'),
]
for path, n, title, url, date, issuer in zj_files:
    raw = open('/tmp/drug/prov/'+path,'rb').read()
    txt = html_to_text(raw.decode('utf-8', errors='replace'))
    body = cut_body(txt, START, ENDS)
    v = '征求意见中' if '征求意见' in title else '现行有效'
    att = att_text_for('sj-zj-%02d' % n)
    if att: body = body + '\n\n' + att
    prov.append({
        'doc_id': 'sj-zj-%02d' % n, 'title': title, 'doc_no': None, 'level': '省级文件',
        'issuer': issuer, 'publish_date': date, 'effective_date': None, 'expire_date': None,
        'validity': v, 'source_url': url, 'retrieved_at': FETCH_DATE,
        'retrieval': 'mpa.zj.gov.cn（curl 实采；yjj.zj.gov.cn 旧域名 503，新域名 mpa.zj.gov.cn；附件 302→OSS 离线解析）', 'source_sha256': sha256_bytes(raw),
        'note': ('附件2 拟收载品种公示稿为 272 个 .docx 的 5.1MB 压缩包，正文文本层留阶段二' if n==4 else None), '_text': body,
    })

# ================= 4b. 阶段二 ①d：浙江炮制规范 272 品种 docx 展开 =================
pzhz = []
ZJ_JAR = '/tmp/drug/prov/att/zj_zj_炮制规范公示_1.bin'
if os.path.exists(ZJ_JAR):
    zj_url = json.load(open('/tmp/drug/prov/zj_sel.json'))['炮制']['url']
    zz = zipfile.ZipFile(ZJ_JAR)
    for name in zz.namelist():
        base = os.path.basename(name)
        if not base.endswith('.docx') or base.startswith('~'):
            continue
        m = re.match(r'^(\d+)\.(.+?)\.docx$', base)
        if not m:
            continue
        num, var = int(m.group(1)), m.group(2)
        data = zz.read(name)
        try:
            text = docx_text(data).strip()
        except Exception as e:
            DUP_WARNINGS.append('pzhz %s 展开失败: %s' % (base, e))
            continue
        if not text:
            DUP_WARNINGS.append('pzhz %s 空文本' % base)
            continue
        pzhz.append({
            'doc_id': 'pzhz-%03d' % num,
            'title': '《浙江省中药炮制规范》（2026版）拟收载品种（第三批）：%s' % var,
            'doc_no': None, 'level': '省级文件', 'issuer': '浙江省药品监督管理局',
            'publish_date': '2026', 'effective_date': None, 'expire_date': None,
            'validity': '公示稿', 'source_url': zj_url, 'retrieved_at': FETCH_DATE,
            'retrieval': 'mpa.zj.gov.cn 公示附件2 压缩包内品种标准 docx 逐件离线解析（阶段二 ①d）',
            'source_sha256': sha256_bytes(data), 'batch': 'zj-paozhi-2026-batch3-%03d' % num,
            'split_brackets': True, '_text': text,
        })

# ================= 4c. 阶段二 ②：31 省铺开（26 省 × 4 件 + 苏粤裁量基准补 2 件） =================
# 源: /tmp/drug2/（select.json 选目 + fetch_prov.py 抓取 + parse_all.py 解析）。
# 每省 4 件：① 规范性文件 ② 许可细则 ③ 裁量基准 ④ 受理/监管专项；取不到的如实挂账（见 checks/report-03.md）。
P2 = '/tmp/drug2/parsed'
PROV_NAME = {'bj':'北京','tj':'天津','sx':'山西','jx':'江西','he':'河北','ha':'河南','cq':'重庆',
             'ln':'辽宁','jl':'吉林','hl':'黑龙江','sh':'上海','ah':'安徽','fj':'福建','nm':'内蒙古',
             'hb':'湖北','hn':'湖南','gx':'广西','hi':'海南','gz':'贵州','yn':'云南','sn':'陕西',
             'gs':'甘肃','qh':'青海','nx':'宁夏','xj':'新疆','xz':'西藏'}
PROV_ISSUER = {'bj':'北京市药品监督管理局','tj':'天津市药品监督管理局','sx':'山西省药品监督管理局',
               'jx':'江西省药品监督管理局','he':'河北省药品监督管理局','ha':'河南省药品监督管理局',
               'cq':'重庆市药品监督管理局','ln':'辽宁省药品监督管理局','jl':'吉林省药品监督管理局',
               'hl':'黑龙江省药品监督管理局','sh':'上海市药品监督管理局','ah':'安徽省药品监督管理局',
               'fj':'福建省药品监督管理局','nm':'内蒙古自治区药品监督管理局','hb':'湖北省药品监督管理局',
               'hn':'湖南省药品监督管理局','gx':'广西壮族自治区药品监督管理局','hi':'海南省药品监督管理局',
               'gz':'贵州省药品监督管理局','yn':'云南省药品监督管理局','sn':'陕西省药品监督管理局',
               'gs':'甘肃省药品监督管理局','qh':'青海省药品监督管理局','nx':'宁夏回族自治区药品监督管理局',
               'xj':'新疆维吾尔自治区药品监督管理局','xz':'西藏自治区药品监督管理局'}
CAT_ORDER = {'gfxwj': 1, 'xuke': 2, 'cz': 3, 'zy': 4}
挂账 = []
if os.path.exists(P2 + '/index.json'):
    p2idx = json.load(open(P2 + '/index.json'))
    by_prov = {}
    for e in p2idx:
        code = 'js' if e['doc_id'].startswith('sj-js-') else ('gd' if e['doc_id'].startswith('sj-gd-') else e['doc_id'].split('-')[1])
        by_prov.setdefault(code, []).append(e)
    for code, entries in by_prov.items():
        entries.sort(key=lambda e: CAT_ORDER.get(e['cat'], 9))
        seq = 0
        start = 5 if code in ('js', 'gd') else 1   # 苏粤补件从 05 起
        for e in entries:
            if e['chars'] < 600:
                挂账.append((code, e['cat'], e['url'], e['chars']))
                continue
            seq += 1
            n = start + seq - 1
            text = open(os.path.join(P2, e['file'])).read()
            title = re.sub(r'\s*[-_|—]\s*[^-|—]{2,20}(药品监督管理局|市场监督管理局|人民政府|政府网|监督管理局|政务网)$', '', e['title']).strip()
            if not title:
                first = next((l.strip() for l in text.split('\n') if len(l.strip()) >= 8), '')
                title = first[:60] or e['doc_id']
            # 日期：优先文内 发布日期，其次 文号年份，最后 URL 年月（精度到月，如实记 note）
            date, date_note = None, None
            if e.get('date'):
                date, date_note = e['date'], '印发通知日期经官网镜像核实'
            else:
                m = re.search(r'(20\d{2})[-年]\s?(\d{1,2})[-月]\s?(\d{1,2})', text[:1200])
                if m:
                    date = '%s-%02d-%02d' % (m.group(1), int(m.group(2)), int(m.group(3)))
                else:
                    m = re.search(r'20(\d{2})', text[:400])
                    if m: date, date_note = '20%s' % m.group(1), 'publish_date 按文号年份推定'
                    else:
                        m = re.search(r'/(20\d{2})(\d{2})/', e['url'])
                        if m: date, date_note = '20%s-%s' % (m.group(1), m.group(2)), 'publish_date 按 URL 年月推定'
                        else: date = '2026'
            issuer = PROV_ISSUER.get(code, PROV_ISSUER.get(code[:-1], '省级药品监督管理部门'))
            if code == 'tj' and '京津冀' in title: issuer = '天津市药品监督管理局 北京市药品监督管理局 河北省药品监督管理局'
            retrieval = '省级官网（curl 实采 + 附件离线解析）' if e.get('att') else '省级官网（curl 实采）'
            if e.get('kind') == 'pdf': retrieval += '；附件 PDF 文本层解析'
            elif e.get('kind') == 'doc': retrieval += '；附件 doc/docx 离线解析'
            note = []
            if date_note: note.append(date_note)
            if e.get('att'): note.append('正文取附件 %s' % e['att'][:90])
            if e.get('reprint'): note.append('县级政府网 reprint（省局原文）')
            if '征求意见' in title or '征求意见' in text[:600]:
                v = '征求意见中'
            else:
                v = '现行有效'
            add_prov(code, PROV_NAME.get(code, code), n, title, e['url'], date, issuer, None, text,
                     retrieval, sha=None, note='；'.join(note) or None)
            prov[-1]['validity'] = v

# C 层版本监测：阶段一 CDE 20 件同步登记版本链
for d in cde:
    d['version_chain'] = '现行' if d.get('validity') == '现行有效' else '征求意见稿（未生效）'

# ================= 4d. 阶段二 ③：直属单位全量 + C 层版本监测（首批 17 件） =================
# 24 家直属单位中 7 家本轮取到源（核查中心/评价中心/药审中心/器审中心/药品大湾区分中心/器械长三角分中心/药品分中心），
# 其余 16 家挂账（线索见 checks/report-04.md）。每件登记版本链 version_chain。
U3 = '/tmp/drug2/u3'
U3_DOCS = [
    # (doc_id, file, kind, title, issuer, url, validity, version_chain)
    ('tz-cfdi-01', 'u3_cfdi1.html', 'html', '关于发布《药物非临床安全性评价研究机构年度报告撰写指南》的通告',
     '国家药品监督管理局药品审核查验中心', 'https://www.cfdi.org.cn/cfdi/resource/news/17014.html', '现行有效', '现行（首次发布）'),
    ('tz-cfdi-02', 'u3_cfdi2.html', 'html', '关于公开征求《抗体偶联药物生产质量管理指南（征求意见稿）》意见的通知',
     '国家药品监督管理局药品审核查验中心', 'https://www.cfdi.org.cn/cfdi/resource/news/16913.html', '征求意见中', '征求意见稿（未生效）'),
    ('tz-cfdi-03', 'u3_cfdi3.html', 'html', '国家药监局关于将《丁基乙酰氨基丙酸乙酯》等4项标准纳入化妆品原料目录的公告',
     '国家药品监督管理局药品审核查验中心', 'https://www.cfdi.org.cn/cfdi/resource/news/17012.html', '现行有效', '现行（目录增补）'),
    ('tz-cdr-01', 'u3_cdr1.html', 'html', '关于发布《医疗器械不良事件报告表》（2026年修订版）的通告',
     '国家药品监督管理局药品评价中心（国家药品监督管理局不良反应监测中心）', 'https://www.cdr-adr.org.cn/tzgg_home/202611/t20261117_51835.html', '现行有效', '现行（2026年修订版，前版被替代）'),
    ('tz-cdr-02', 'u3_cdr2.html', 'html', '关于公开征求《注册人基于网络交易数据报告医疗器械不良事件工作指南（征求意见稿）》意见的通知',
     '国家药品监督管理局药品评价中心（国家药品监督管理局不良反应监测中心）', 'https://www.cdr-adr.org.cn/tzgg_home/202612/t20261208_51863.html', '征求意见中', '征求意见稿（未生效）'),
    ('tz-cdr-03', 'u3_cdr3.html', 'html', '关于公开征求《医疗机构开展医疗器械警戒工作指南（征求意见稿）》意见的通知',
     '国家药品监督管理局药品评价中心（国家药品监督管理局不良反应监测中心）', 'https://www.cdr-adr.org.cn/tzgg_home/202611/t20261103_51813.html', '征求意见中', '征求意见稿（未生效）'),
    ('tz-cdr-04', 'u3_cdr4.html', 'html', '关于公开征求《植入式脑机接口手部运动功能代偿系统个例不良事件报告指南（征求意见稿）》意见的通知',
     '国家药品监督管理局药品评价中心（国家药品监督管理局不良反应监测中心）', 'https://www.cdr-adr.org.cn/tzgg_home/202610/t20261019_51788.html', '征求意见中', '征求意见稿（未生效）'),
    ('tz-cde-01', 'u3_cde1.html', 'html', '国家药监局关于发布仿制药参比制剂目录（第一百一十一批）的通告（2026年第44号）',
     '国家药品监督管理局药品审评中心', 'https://www.nmpa.gov.cn/xxgk/ggtg/ypggtg/ypqtggtg/20261201102446129.html', '现行有效', '现行（第一百一十一批，前批被替代）'),
    ('tz-cde-02', 'u3_cde2.html', 'html', '国家药监局关于优化细胞与基因治疗药品审评审批有关事项的公告（2026年第115号）',
     '国家药品监督管理局药品审评中心', 'https://www.nmpa.gov.cn/xxgk/ggtg/ypggtg/ypqtggtg/20261204150407154.html', '现行有效', '现行（首次发布）'),
    ('tz-cde-03', 'u3_cde3.html', 'html', '中药保护品种公告（第39号）（2026年第110号）',
     '国家药品监督管理局药品审评中心（兼国家中药品种保护审评委员会）', 'https://www.nmpa.gov.cn/xxgk/ggtg/ypggtg/zhybhpzh/zhybhpzhgg/20261123141135178.html', '现行有效', '现行（第39号，前号被替代）'),
    ('tz-cde-04', 'u3_cde4.html', 'html', '国家药监局关于适用《M15：模型引导的药物研发一般原则》国际人用药品注册技术协调会指导原则的公告（2026年第119号）',
     '国家药品监督管理局药品审评中心', 'https://www.nmpa.gov.cn/xxgk/ggtg/ypggtg/ypqtggtg/20261209165628139.html', '现行有效', '现行（ICH M15 转化适用）'),
    ('tz-cmde-01', 'u3_cmde1.txt', 'txt', '国家药监局关于全面开展医疗器械临床试验方案前置咨询服务的通告（2026年第40号）',
     '国家药品监督管理局医疗器械技术审评中心', 'https://www.cmde.org.cn/flfg/fgwj/tz/20261116134200161.html', '现行有效', '现行（2027-01-01 施行）'),
    ('tz-cmde-02', 'u3_cmde2.txt', 'txt', '国家药监局关于发布YY/T 2029—2026《脑机接口医疗器械 用于人工智能算法的脑电数据集质量要求与评价方法》医疗器械行业标准的公告（2026年第79号）',
     '国家药品监督管理局医疗器械技术审评中心', 'https://www.cmde.org.cn/flfg/fgwj/ggtg/20261123093318154.html', '现行有效', '现行（制定标准，无替代）'),
    ('tz-cmde-03', 'u3_cmde3.txt', 'txt', '国家药监局关于发布《牙科学 光固化机》等46项医疗器械行业标准 公告（2026年第76号）',
     '国家药品监督管理局医疗器械技术审评中心', 'https://www.cmde.org.cn/flfg/fgwj/ggtg/20260831143233118.html', '现行有效', '现行（46 项，附件表含逐项替代关系）'),
    ('tz-fen-01', 'u3_fen1.html', 'html', '《斑秃治疗药物临床试验技术指导原则》',
     '国家药品监督管理局药品审评检查大湾区分中心', 'https://www.gbacdei.org.cn/dwq/news/details/2125037698224885760', '现行有效', '现行（分中心发布）'),
    ('tz-fen-02', 'u3_fen2.html', 'html', '《青少年体重管理适应症临床试验设计指导原则》',
     '国家药品监督管理局药品审评检查大湾区分中心', 'https://www.gbacdei.org.cn/dwq/news/details/2125037004969349120', '现行有效', '现行（分中心发布）'),
    ('tz-fen-03', 'u3_fen3.html', 'html', '关于公开征求《无菌咬口注册审查指导原则（征求意见稿）》等10项第二类医疗器械注册审查指导原则意见的通知',
     '国家药品监督管理局医疗器械技术审评检查长三角分中心', 'https://www.ydcmdei.org.cn/article/1012', '征求意见中', '征求意见稿（10 项，未生效）'),
    # ---- 挂账清理批次（阶段三协调后 2026-12-10 补收 3 件） ----
    ('tz-ydwc-01', '../u3b/u3b_ydwc.txt', 'txt', '国家药监局 国家卫生健康委关于颁布2025年版《中华人民共和国药典》的公告（2025年第29号）',
     '国家药典委员会（承担）；国家药监局 国家卫生健康委 颁布', 'https://www.gov.cn/zhengce/zhengceku/202503/content_7015682.htm', '现行有效', '现行（2025年版，前版 2020 被替代）'),
    ('tz-zjy-01', '../u3b/u3b_zjy.txt', 'txt', '中国食品药品检定研究院国家药品标准物质目录',
     '国家药品检定院（中检院）', 'https://www.nidc.org.cn/directory/web/nifdc/infoAttach/34c1993e-73eb-4a7e-a3ff-20240cbabb47.pdf', '现行有效', '现行（目录持续增补，无替代关系）'),
    ('tz-ydc-01', '../u3b/u3b_ydc1.txt', 'txt', '国家药监局关于印发优化中药补充申请审评审批程序改革工作方案的通知',
     '国家药品监督管理局药品审评检查长三角分中心（政策法规栏转载）', 'https://www.ydcdei.org.cn/policy/show/1299342763749552128', '现行有效', '现行（分中心转载，原文以 nmpa 为准）'),
]
U3_ATT = {'tz-cmde-02': 'u3_cmde2_att.txt', 'tz-cmde-03': 'u3_cmde3_att.txt'}
if os.path.isdir(U3):
    for doc_id, fn, kind, title, issuer, url, validity, vchain in U3_DOCS:
        p = os.path.join(U3, fn)
        if not os.path.exists(p):
            DUP_WARNINGS.append('u3 %s 缺件' % fn)
            continue
        if kind == 'txt':
            body = open(p).read()
        else:
            raw = open(p, 'rb').read()
            body = html_to_text(raw.decode('utf-8', errors='replace'))
            body = cut_body(body, START, ENDS)
        att = U3_ATT.get(doc_id)
        if att and os.path.exists(os.path.join(U3, att)):
            body += '\n\n【附件全文】' + open(os.path.join(U3, att)).read()
        m = re.search(r'20(\d{2})-(\d{2})-(\d{2})', body[:400]) or re.search(r'发布时间：(20\d{2}-\d{2}-\d{2})', body[:400])
        date = m.group(1) if m and m.lastindex == 0 else (m.group(0) if m else None)
        if not date:
            m2 = re.search(r'/(20\d{2})(\d{2})/', url)
            date = '%s-%s' % (m2.group(1), m2.group(2)) if m2 else '2026'
        prov.append({
            'doc_id': doc_id, 'title': title, 'doc_no': None, 'level': '直属单位文件',
            'issuer': issuer, 'publish_date': date, 'effective_date': None, 'expire_date': None,
            'validity': validity, 'version_chain': vchain,
            'source_url': url, 'retrieved_at': FETCH_DATE,
            'retrieval': '直属单位官网（curl 实采%s）' % ('；BrowserOS neo 渲染（反爬 202）' if 'cmde' in doc_id and kind=='txt' else '；附件 doc 离线解析' if doc_id in U3_ATT else ''),
            'source_sha256': None, 'note': None, '_text': body,
        })

# ================= 4e. item 88 阶段四：31 省补量 + 直属缺口 + 办事流程级 =================
# 主人 2026-12-14 拍板两步：①全国各省覆盖（甘肃补采 + 每省扩量 ≥10 或全量 + 直属缺口）
# ②办事流程级扩展（受理指南/服务指南/抽检公告等程序性文件，level 新档「办事指南/流程文件」）。
# 工件：/tmp/drug3/batch/prov88.json（26 省 curl 实采 + 甘津疆川 neo 通道，parse88.py 解析）
#       /tmp/drug3/batch/neo88.json（3 区域分中心 + 11 家直属单位，含药学会 2 件）
P4 = '/tmp/drug3/batch'
FETCH_DATE4 = '2026-12-14'
P4_NOTE_MAP = {}   # doc_id → note 累积（日期推定说明等）
if os.path.exists(os.path.join(P4, 'prov88.json')):
    for e in json.load(open(os.path.join(P4, 'prov88.json'), encoding='utf-8')):
        doc_id = 'sj-%s-%02d' % (e['doc_code'], e['n'])
        note = []
        if e.get('date_note'): note.append(e['date_note'])
        prov.append({
            'doc_id': doc_id, 'title': e['title'], 'doc_no': None,
            'level': e['level'], 'issuer': e['issuer'],
            'publish_date': e['date'], 'effective_date': None, 'expire_date': None,
            'validity': e['validity'],
            'source_url': e['url'], 'retrieved_at': FETCH_DATE4,
            'retrieval': e['retrieval'], 'source_sha256': e.get('sha256'),
            'note': '；'.join(note) or None, '_text': e['text'],
        })
if os.path.exists(os.path.join(P4, 'neo88.json')):
    for e in json.load(open(os.path.join(P4, 'neo88.json'), encoding='utf-8')):
        note = []
        if e.get('date_note'): note.append(e['date_note'])
        prov.append({
            'doc_id': e['doc_id'], 'title': e['title'], 'doc_no': None,
            'level': e['level'], 'issuer': e['issuer'],
            'publish_date': e['date'], 'effective_date': None, 'expire_date': None,
            'validity': e['validity'], 'version_chain': e.get('version_chain'),
            'source_url': e['url'], 'retrieved_at': FETCH_DATE4,
            'retrieval': e['retrieval'], 'source_sha256': e.get('sha256'),
            'note': '；'.join(note) or None, '_text': e['text'],
        })

# ================= 4g. 分中心全量批次（2026-12-14 主人补拍板：7 家区域分中心全覆盖） =================
# 工件：/tmp/drug3/batch/subcen88.json（parse_subcen.py）——
# 药审/器审长三角、药品/器审大湾区 4 家官网栏目全量（通知公告/法规文件/
# 指导原则/政策解读；分页 neo 渲染，详情页 curl）+ 7 家分中心 NMPA 人事信息栏
# 全部发文（京津冀/华中/西南含联合件，neo 渲染实采）。
# 编号口径：存量 tz-fen-01..06 / tz-ydc-01 / tz-ylqxdwq-01 不覆盖；新增按
# 分中心各自码系续编（ydc 02 起 / ylcsj / ypdwq / ylqxdwq 02 起 / jjj / hz / xn / fen3），
# 同中心双码系登记于 CORRECTIONS C-010。
P4G = '/tmp/drug3/batch/subcen88.json'
FETCH_DATE4G = '2026-12-14'
if os.path.exists(P4G):
    for e in json.load(open(P4G, encoding='utf-8')):
        note = []
        if e.get('date_note'): note.append(e['date_note'])
        prov.append({
            'doc_id': e['doc_id'], 'title': e['title'], 'doc_no': None,
            'level': e['level'], 'issuer': e['issuer'],
            'publish_date': e['date'], 'effective_date': None, 'expire_date': None,
            'validity': e['validity'], 'version_chain': e.get('version_chain'),
            'source_url': e['url'], 'retrieved_at': FETCH_DATE4G,
            'retrieval': e['retrieval'], 'source_sha256': e.get('sha256'),
            'note': '；'.join(note) or None, '_text': e['text'],
        })

# ================= 组装 =================
os.makedirs(os.path.join(OUT, 'checks'), exist_ok=True)
docs = laws + rules + cde + prov + pzhz

# ---------- 阶段五（item 110）：部门规章 28 件源 sha256 补录 ----------
# 与 scripts/backfill_phase5_gaps.py A 节同源：留证 html.gz 在位则解压复算；
# 否则按 source_url 查台账 provenance 留证照录。复跑时产物与已落盘语料对齐。
import gzip as _gzip


def _phase5_sha_backfill(d):
    if d.get('source_sha256') or d['level'] != '部门规章':
        return
    m = re.search(r'留证\s*(incoming/\S+?\.gz)', d.get('retrieval', ''))
    if m and os.path.exists(os.path.join(DATA, m.group(1))):
        with _gzip.open(os.path.join(DATA, m.group(1)), 'rb') as f:
            d['source_sha256'] = sha256_bytes(f.read())
        d['source_file'] = m.group(1) + '（留证 gzip，sha256 按解压后源 html 复算）'
        return
    u = (d.get('source_url') or '').strip()
    pdir = os.path.join(DATA, 'provenance')
    if not os.path.isdir(pdir):
        return
    for fn in sorted(os.listdir(pdir)):
        if not fn.endswith('.json'):
            continue
        try:
            j = json.load(open(os.path.join(pdir, fn), encoding='utf-8'))
        except Exception:
            continue
        if (j.get('source_url') or '').strip() == u and j.get('sha256'):
            d['source_sha256'] = j['sha256']
            d['source_file'] = 'provenance/%s（台账留证照录）' % fn
            d['retrieval'] = ('OpenLawData 库内条文级文本（nbmgzh/govcn 通道，'
                              '留证 provenance/%s）' % fn)
            return


for _d in docs:
    _phase5_sha_backfill(_d)

# ---------- 阶段五收尾（item 143）：DRAFT 状态登记 ----------
# 与 scripts/register_draft_corpus.py 同源：公示/征求意见态 417 件带
# doc_status/doc_status_reason（插在 full_text 之前，复跑与已落盘语料字节一致）；
# 现行态无字段，恒等式现行计数口径不混入 DRAFT 态。
DRAFT_REASONS = {
    '公示稿': ('S-006 草案状态标记：validity=公示稿——浙江省中药炮制规范'
               '（2026版）拟收载品种公示批（阶段二 ①d 附件2 docx 逐件登记，'
               '正式文本未施行）；item 143 按 DRAFT 口径登记，不计入现行有效数'),
    '征求意见中': ('S-006 草案状态标记：validity=征求意见中——征求意见阶段、'
                   '正式文本待发布；与 results DRAFT 行同源，'
                   'item 143 补状态字段登记'),
    '修订中（有征求意见稿）': ('S-006 草案状态标记：validity=修订中（有征求'
                               '意见稿）——修订进行中有征求意见稿并案；'
                               '与 results DRAFT 行同源，item 143 补状态字段登记'),
}


def _phase5_draft_status(d):
    v = d.get('validity') or ''
    reason = DRAFT_REASONS.get(v)
    if not reason or d.get('doc_status'):
        return d
    out = {}
    for k, val in d.items():
        if k == 'full_text' and 'doc_status' not in out:
            out['doc_status'] = 'DRAFT'
            out['doc_status_reason'] = reason
        out[k] = val
    if 'doc_status' not in out:
        out['doc_status'] = 'DRAFT'
        out['doc_status_reason'] = reason
    return out


docs = [_phase5_draft_status(d) for d in docs]

all_articles = []
for d in docs:
    text = d.pop('_text')
    d['full_text'] = text
    d['full_text_sha256'] = sha256_str(text)
    d['article_count'] = None
    has = d['level'] in ('法律','行政法规','部门规章')
    if has:
        arts = build_articles(d['doc_id'], text)
        # 若切分条数少于 90% 预期，退回全文单条
        if len(arts) < 10:
            arts = build_articles(d['doc_id'], '全文\n' + text, has_articles=False)
        d['article_count'] = len(arts)
    else:
        # 指导原则/省级：先探测是否 条 结构（行首 第X条 密集且首条为第一条）
        heads = [h+'条' for h in re.findall(r'(?m)^\s*(第[一二三四五六七八九十百零千]+)条', text)]
        idxs = {art_index(h) for h in heads if art_index(h)}
        k = 0
        while k+1 in idxs: k += 1
        article_style = k >= 8
        if article_style:
            arts = build_articles(d['doc_id'], text)
            d['article_count'] = len(arts)
            d['structure'] = 'article'
        else:
            sec_re = r'(?m)^(?=[一二三四五六七八九十]{1,3}、)'
            if d.get('split_brackets'):   # 阶段二 ①d：炮制规范按【名称】【炮制】…切节
                sec_re = r'(?m)^(?=[一二三四五六七八九十]{1,3}、|【[^】]{2,14}】)'
            sections = re.split(sec_re, text)
            sections = [s for s in sections if s.strip()]
            arts = []
            for i, s in enumerate(sections, 1):
                arts.append({'art_id': '%s#S%03d' % (d['doc_id'], i), 'doc_id': d['doc_id'],
                             'article_no': None, 'art_index': None, 'order': i,
                             'text': s.strip(), 'paragraphs': [{'p_index':1,'text': s.strip()}]})
            d['article_count'] = len(arts) if len(arts) > 1 else None
            d['section_count'] = len(arts) if len(arts) > 1 else 0
            d['structure'] = 'section'
    d.pop('source_file', None) if not d.get('source_file') else None
    all_articles.extend(arts)

# 标题索引（跨文档引用解析）
title_map = {}
def norm_title(t):
    t = re.sub(r'[（(][^）)]*[）)]', '', t)
    t = t.replace('中华人民共和国','').replace('《','').replace('》','')
    return t.strip()
for d in docs:
    title_map.setdefault(norm_title(d['title']), set()).add(d['doc_id'])
# 常用简称
alias = {
    '药品管理法':'ypfl-2019','疫苗管理法':'ypmfl-2019',
    '药品管理法实施条例':'ypstl-2026','药品管理法实施条例（2002）':'ypstl-2002',
    '疫苗管理法（2019）':'ypmfl-2019',
    # 阶段二 ①b 三条例
    '医疗器械监督管理条例':'jlqx-2024','麻醉药品和精神药品管理条例':'mjyl-2024',
    '化妆品监督管理条例':'hzstl-2020',
}
doc_by_id = {d['doc_id']: d for d in docs}

# ================= 交叉引用 =================
xrefs = []
xr_seen = set()
BRACKET_ART = re.compile(r'《([^《》]{2,40})》\s*(第[一二三四五六七八九十百零千]+条)((?:[、，,]\s*(?:第[一二三四五六七八九十百零千]+条))*)')
THISLAW = re.compile(r'(?:本办法|该办法|本细则|本法|该法)((?:第[一二三四五六七八九十百零千]+条)(?:[、，,]\s*(?:第[一二三四五六七八九十百零千]+条))*)')
NAMED_ART = re.compile(r'(?:中华人民共和国)?(麻醉药品和精神药品管理条例|药品管理法实施条例|化妆品监督管理条例|药品管理法|疫苗管理法|医疗器械监督管理条例)((?:第[一二三四五六七八九十百零千]+条)(?:[、，,](?:第[一二三四五六七八九十百零千]+条))*)')
BARE_ART = re.compile(r'(?<![》])第([一二三四五六七八九十百零千]+)条')
KWMAP = {'药品管理法实施条例':'ypstl-2026','麻醉药品和精神药品管理条例':'mjyl-2024',
         '化妆品监督管理条例':'hzstl-2020','药品管理法':'ypfl-2019','疫苗管理法':'ypmfl-2019',
         '医疗器械监督管理条例':'jlqx-2024','药品经营和使用质量管理办法':'gz-5ed51048bf2e'}

# ---------- 阶段二 ①a：悬空引用归属（法名跨行/简称书写，附件大表处罚依据块） ----------
# 近邻法名归属：回看 600 字（按匹配末端去重，同末端取更长法名）与前看 1200 字（按起点去重），
# 取最近者；自指（本基准/本细则 第X条 = 自身 order X 的序号指涉）另归 target_art。
BACKSCAN_TITLES = []
_bs_seen = set()
for _d in docs:
    _t = re.sub(r'[（(][^（()）]*[）)]', '', _d['title']).strip()
    for _v in {_t, _t.replace('中华人民共和国', '')}:
        if _v and _v not in _bs_seen:
            _bs_seen.add(_v)
            BACKSCAN_TITLES.append((_v, _d['doc_id']))
BACKSCAN_TITLES += [
    ('药品经营和使用质量管理办法','gz-5ed51048bf2e'),   # 简称别名
    ('麻醉药品和精神药品生产管理办法',None),
    ('山东省药品使用条例',None),
    ('生物制品批签发管理办法',None),
    ('电子商务法',None),
    ('进口药材管理办法',None),
    ('易制毒化学品管理条例',None),
]
SELF_PAT = re.compile(r'(本基准|本细则|本程序|本办法)第([一二三四五六七八九十百零千]+)条')

def backscan(text, pos):
    best = None   # (dist, side, title, did)
    ends = {}     # 回溯：按匹配末端去重，同末端取更长法名（药品管理法实施条例 > 药品管理法）
    for t, did in BACKSCAN_TITLES:
        i = text.rfind(t, 0, pos)
        if i < 0:
            continue
        end = i + len(t)
        if pos - end > 600:
            continue
        cur = ends.get(end)
        if cur is None or len(t) > len(cur[0]):
            ends[end] = (t, did, i)
    for end, (t, did, i) in ends.items():
        dist = pos - end
        if best is None or dist < best[0]:
            best = (dist, 'back', t, did)
    starts = {}   # 前看：按起点去重
    for t, did in BACKSCAN_TITLES:
        j = text.find(t, pos)
        if j < 0 or j - pos > 1200:
            continue
        cur = starts.get(j)
        if cur is None or len(t) > len(cur[0]):
            starts[j] = (t, did)
    for j, (t, did) in starts.items():
        dist = j - pos
        if best is None or dist < best[0]:
            best = (dist, 'fwd', t, did)
    if best:
        tname = best[2]
        if '电子商务' in tname:
            tname = '中华人民共和国电子商务法'
        return ('title', tname, best[3])
    win = text[max(0, pos-220):pos]
    m = None
    for mm in SELF_PAT.finditer(win):
        m = mm
    if m:
        return ('self', m.group(0), m.group(2))
    return None

def attrib_dangling(a, text, pos, no, own):
    """阶段二 ①a：悬空裸/本法引用的归属，返回 xref dict 或 None。"""
    bs = backscan(text, pos)
    if bs and bs[0] == 'title':
        _, tname, did = bs
        if did and did != a['doc_id']:
            tobj = next((x for x in all_articles if x['doc_id']==did and x['article_no']==no), None)
            return {'source_art': a['art_id'], 'source_doc': a['doc_id'], 'raw': no,
                    'target_title': tname, 'target_doc': did, 'target_article_no': no,
                    'status': 'resolved' if tobj else 'external-named',
                    'target_exists': bool(tobj) if tobj else None,
                    'attrib': 'phase2-backscan'}
        if not did:
            return {'source_art': a['art_id'], 'source_doc': a['doc_id'], 'raw': no,
                    'target_title': tname, 'target_doc': None, 'target_article_no': no,
                    'status': 'external-named', 'target_exists': None,
                    'attrib': 'phase2-backscan'}
    if bs and bs[0] == 'self':
        idx = art_index('第%s条' % bs[2])
        tgt = next((x for x in all_articles if x['doc_id']==a['doc_id'] and x['order']==idx), None)
        if tgt:
            return {'source_art': a['art_id'], 'source_doc': a['doc_id'], 'raw': no,
                    'target_title': None, 'target_doc': a['doc_id'], 'target_article_no': None,
                    'target_art': tgt['art_id'], 'status': 'intra-resolved', 'target_exists': True,
                    'note': '序号指涉（附件表 第%d 项，非条文）' % idx, 'attrib': 'phase2-backscan'}
    return None
for a in all_articles:
    doc = doc_by_id[a['doc_id']]
    text = a['text']
    for m in NAMED_ART.finditer(text):
        name = m.group(1)
        refs = re.findall(r'第[一二三四五六七八九十百零千]+条', m.group(2))
        target = KWMAP[name]
        own = {x['article_no'] for x in all_articles if x['doc_id']==a['doc_id'] and x['article_no']}
        for tno in refs:
            tt = target or a['doc_id']
            if tt == a['doc_id'] and tno in own:
                status = 'intra-resolved'
            elif target is None:
                status = 'external-named'
            else:
                status = 'resolved-alias'
            key = (a['art_id'], 'named', name, tno)
            if key in xr_seen: continue
            xr_seen.add(key)
            tobj = next((x for x in all_articles if x['doc_id']==tt and x['article_no']==tno), None) if target else None
            xrefs.append({'source_art': a['art_id'], 'source_doc': a['doc_id'], 'raw': m.group(0),
                          'target_title': name, 'target_doc': target, 'target_article_no': tno,
                          'status': status, 'target_exists': bool(tobj) if target else None})
    for m in THISLAW.finditer(text):
        # 本法/该法 → 向前 160 字内最近的 《X》 定主法
        back = text[max(0, m.start()-400):m.start()]
        fwd = text[m.end():m.end()+80]
        tm = None
        for bm in re.finditer(r'《([^《》]{2,40})》', back):
            tm = bm.group(1)
        if not tm:
            for bm in re.finditer(r'《([^《》]{2,40})》', fwd):
                tm = bm.group(1); break
        target = title_map.get(norm_title(tm)) if tm else None
        target = sorted(target)[0] if target else None
        if target is None and any(x['article_no'] for x in all_articles if x['doc_id']==a['doc_id']):
            # 本文即「本法/本办法」所指（法律/法规/规章/细则行文）
            target = a['doc_id']
        for tno in re.findall(r'第[一二三四五六七八九十百零千]+条', m.group(1)):
            key = (a['art_id'], 'thislaw', tm or '?', tno)
            if key in xr_seen: continue
            xr_seen.add(key)
            own = {x['article_no'] for x in all_articles if x['doc_id']==a['doc_id'] and x['article_no']}
            st = 'intra-resolved' if (target == a['doc_id'] and tno in own) else ('resolved-alias' if target else 'unresolved-thislaw')
            if target == a['doc_id'] and tno not in own: st = 'intra-dangling'
            tobj = next((x for x in all_articles if x['doc_id']==target and x['article_no']==tno), None) if target else None
            rec = {'source_art': a['art_id'], 'source_doc': a['doc_id'], 'raw': '本法'+tno,
                   'target_title': tm, 'target_doc': target, 'target_article_no': tno,
                   'status': st, 'target_exists': bool(tobj) if target else None}
            if st in ('unresolved-thislaw', 'intra-dangling'):
                fix = attrib_dangling(a, text, m.start(), tno, own)
                if fix and fix.get('target_article_no') == tno:
                    rec = fix
            xrefs.append(rec)
    thislaw_spans = [(mm.start(), mm.end()) for mm in THISLAW.finditer(text)]
    bracket_spans = [(mm.start(), mm.end()) for mm in BRACKET_ART.finditer(text)]
    for m in BRACKET_ART.finditer(text):
        refs = [m.group(2)] + re.findall(r'第[一二三四五六七八九十百零千]+条', m.group(3) or '')
        tname = norm_title(m.group(1))
        hits = title_map.get(tname)
        if hits:
            target = sorted(hits)[0]
            # 选与引用文档同代/现行版本
            status = 'resolved'
        else:
            for kw, did in list(KWMAP.items()):
                if kw in tname:
                    target = did; status = 'resolved-alias'; break
            else:
                target, status = None, 'external'
        own = {x['article_no'] for x in all_articles if x['doc_id']==a['doc_id'] and x['article_no']}
        for tno in refs:
            key = (a['art_id'], 'bracket', m.group(1), tno)
            if key in xr_seen: continue
            xr_seen.add(key)
            if target and target == a['doc_id'] and tno in own:
                status = 'intra-resolved'
            tobj = next((x for x in all_articles if x['doc_id']==target and x['article_no']==tno), None) if target else None
            xrefs.append({'source_art': a['art_id'], 'source_doc': a['doc_id'], 'raw': '《%s》%s' % (m.group(1), tno),
                          'target_title': m.group(1), 'target_doc': target, 'target_article_no': tno,
                          'status': status, 'target_exists': bool(tobj) if status.startswith('resolved') or status=='resolved-alias' else None})
    # 文内裸引用（同文档）；已被 NAMED_ART 覆盖的位置跳过
    named_spans = [(mm.start(), mm.end()) for mm in NAMED_ART.finditer(text)] + bracket_spans + thislaw_spans
    own = {x['article_no'] for x in all_articles if x['doc_id']==a['doc_id'] and x['article_no']}
    for m in BARE_ART.finditer(text):
        if any(s <= m.start() and m.end() <= e for s, e in named_spans): continue
        no = '第%s条' % m.group(1)
        head = text[max(0,m.start()-12):m.start()]
        if '《' in head and '》' in head[-3:]: continue  # 已按《》处理
        if no == a['article_no']: continue
        if not re.match(r'^\s*[（(【]', text[max(0,m.start()-1):m.start()]): pass
        key = (a['art_id'], 'bare', no, m.start()//50)
        if key in xr_seen: continue
        xr_seen.add(key)
        sug = None
        if no not in own:
            for c in ('ypfl-2019','ypmfl-2019'):
                if any(x['doc_id']==c and x['article_no']==no for x in all_articles):
                    sug = c; break
        if no in own:
            xrefs.append({'source_art': a['art_id'], 'source_doc': a['doc_id'], 'raw': no,
                          'target_title': None, 'target_doc': a['doc_id'], 'target_article_no': no,
                          'status': 'intra-resolved', 'target_exists': True,
                          **({'suggest_doc': sug} if sug else {})})
        else:
            # 阶段二 ①a：悬空裸引用回溯归属（法名跨行书写在附件大表）
            fix = attrib_dangling(a, text, m.start(), no, own)
            xrefs.append(fix if fix else {
                'source_art': a['art_id'], 'source_doc': a['doc_id'], 'raw': no,
                'target_title': None, 'target_doc': a['doc_id'], 'target_article_no': no,
                'status': 'intra-dangling', 'target_exists': False,
                **({'suggest_doc': sug} if sug else {})})

# ---------- 阶段二 ①b：三条例入库后闭合存量外部引用 ----------
CLOSE_DOCS = {'麻醉药品和精神药品管理条例':'mjyl-2024','化妆品监督管理条例':'hzstl-2020','医疗器械监督管理条例':'jlqx-2024'}
own_by_doc = {}
for x in all_articles:
    own_by_doc.setdefault(x['doc_id'], set()).add(x['article_no'])
closed = 0
for x in xrefs:
    if x['status'] in ('external', 'external-named') and x.get('target_title') in CLOSE_DOCS:
        did = CLOSE_DOCS[x['target_title']]
        if x.get('target_article_no') in own_by_doc.get(did, set()):
            x['target_doc'] = did; x['status'] = 'resolved-alias'
            x['target_exists'] = True; x['attrib'] = 'phase2-close-三条例'
            closed += 1
print('三条例闭合存量外部引用:', closed)

# ---------- 阶段二 ④：双版本条例归属修正（2002 无此条号而 2026 有 → 改指 2026） ----------
no2002 = {x['article_no'] for x in all_articles if x['doc_id']=='ypstl-2002'}
no2026 = {x['article_no'] for x in all_articles if x['doc_id']=='ypstl-2026'}
retargeted = 0
for x in xrefs:
    if x.get('target_doc') == 'ypstl-2002' and x.get('target_article_no'):
        if x['target_article_no'] not in no2002 and x['target_article_no'] in no2026:
            x['target_doc'] = 'ypstl-2026'; x['target_exists'] = True
            x['attrib'] = 'phase2-④-双版本条例按条号存在性改指 2026 修订版'
            retargeted += 1
print('双版本条例归属修正:', retargeted)

# ================= 写盘 =================
def write_jsonl(name, rows):
    p = os.path.join(OUT, name)
    with open(p, 'w', encoding='utf-8', newline='\n') as f:
        for r in rows:
            f.write(json.dumps(r, ensure_ascii=False) + '\n')
    return p

for d in docs:
    d['text_chars'] = len(d['full_text'])
write_jsonl('documents.jsonl', docs)
write_jsonl('articles.jsonl', all_articles)
write_jsonl('xrefs.jsonl', xrefs)

files = {}
for name in ['documents.jsonl','articles.jsonl','xrefs.jsonl']:
    raw = open(os.path.join(OUT,name),'rb').read()
    files[name] = {'sha256': sha256_bytes(raw), 'bytes': len(raw), 'records': sum(1 for _ in open(os.path.join(OUT,name)))}

levels = {}
for d in docs: levels[d['level']] = levels.get(d['level'],0)+1
_draft_counts = {}
for _d in docs:
    if 'doc_status' in _d:
        _draft_counts[_d['validity']] = _draft_counts.get(_d['validity'], 0) + 1
_draft_total = sum(_draft_counts.values())
_draft_counts = {k: _draft_counts[k] for k in sorted(_draft_counts)}
_draft_counts['total'] = _draft_total
manifest = {
    'dataset': 'drug-reg-lean-corpus',
    'title': '中国药监法规 Lean 化·语料层（阶段二增量）',
    'version': '2',
    'phase': 2,
    'generated_at': datetime.datetime.utcnow().strftime('%Y-%m-%dT%H:%M:%SZ'),
    'generator': '/tmp/drug/build_corpus.py（本仓 scripts/build_drug_corpus.py 可复跑）',
    'scope': 'public',
    'source': {
        'flk': 'https://flk.npc.gov.cn（法律/行政法规，官方 docx 存量；阶段二补三条例：器审/麻精/化妆品，台账 law_id 见 documents 行）',
        'nmpa': 'NMPA 官网规章栏目 + samr 外链（部门规章，经 OpenLaw nbmgzh 通道）',
        'cde': 'https://www.cde.org.cn 指导原则专栏（阶段二 ①c：2 件扫描版经 mineru OCR，dual3090 解析）',
        'provincial': '江苏 da.jiangsu.gov.cn / 广东 mpa.gd.gov.cn / 山东 mpa.shandong.gov.cn / 四川 yjj.sc.gov.cn / 浙江 mpa.zj.gov.cn（阶段二 ①d：浙江炮制 272 品种 docx 展开）',
        'provincial_phase4': '阶段四（item 88）：29 省局官网（curl 实采为主；甘肃 yjj.gansu.gov.cn 412 / 天津 scjg.tj.gov.cn JS 清单 / 新疆 mpa.xinjiang.gov.cn 403 / 四川 yjj.sc.gov.cn 清单 403 走 BrowserOS neo 渲染）+ 中国药学会 cpa.org.cn（curl）',
        'zhishu_phase4': '阶段四（item 88）：NMPA 官网直属单位栏（BrowserOS neo 渲染，www.nmpa.gov.cn 412 反爬）+ 中国药学会官网；无独立发文栏目/检索无果的 4 家记「无公开发文」（checks/report-07.md）',
    },
    'counts': {
        'documents': len(docs),
        'articles': len(all_articles),
        'xrefs': len(xrefs),
        'levels': levels,
        'article_docs': sum(1 for d in docs if d['level'] in ('法律','行政法规','部门规章')),
        'guideline_docs': sum(1 for d in docs if d['level']=='指导原则'),
        'provincial_docs': sum(1 for d in docs if d['level']=='省级文件'),
        'procedure_docs': sum(1 for d in docs if d['level']=='办事指南/流程文件'),
    },
    'files': files,
    'numbering': {
        'article': '第X条 按原文照录；art_index 为中文数字换算值',
        'paragraph': '款无编号，p_index 为位置序号（1 起）',
        'item': '项/目按原文标记（（一）/1.），item_index 为出现序号',
        'section': '指导原则与省级文件无条结构，按 一、二、… 节切分（art_id 后缀 S；炮制品种另按【】标题切节）',
    },
    'phase4': {
        'provinces': '阶段四（item 88 ①）：31 省覆盖收口——甘肃 10 件补采（唯一零覆盖省）；26 省扩量（每省 ≥10 件或该省该类全量）；甘/津/疆/川走 BrowserOS neo 反爬通道；浙江 276 件不重复采',
        'zhishu': '阶段四（item 88 ①）：直属缺口处置——京津冀/华中/西南 3 分中心 + 受理/机关服务/研修/执业药师/健康传媒/南方所/器械大湾区/药学会 入库；信息/新闻宣传/特药/国际交流 4 家记「无公开发文」（checks/report-07.md 台账）',
        'procedure': '阶段四（item 88 ②）：程序性文件新档「办事指南/流程文件」入库（受理指南/服务指南/办事流程/抽检公告等），check_drug_corpus 允许集合同步',
        'scope_note': 'Lean 只保证参照图自洽，不保证抽取忠实；忠实性由 provenance 台账承担',
    },
    'draft_registry': {
        'as_of': '2026-12-15', 'item': 143,
        'script': 'scripts/register_draft_corpus.py（生成器组装段同源）',
        'fields': ('documents.jsonl 逐件 doc_status/doc_status_reason——'
                   'DRAFT 态带字段，现行态无字段，以字段有无区分'),
        'counts': _draft_counts,
        'caliber': ('恒等式现行计数口径不动（counts.documents 全量含 DRAFT 态，'
                    '现行有效数经 doc_status 字段有无与 DRAFT 态可区分）；'
                    'results/faults.jsonl DRAFT 行与本登记同源；'
                    '门禁 check_drug_corpus 第 11 段验恒等'),
    },
    'phase2': {
        'attrib': '阶段二 ①a：26 处悬空引用经回溯归属（backscan，回看 220 字内最近法名/序号自指）全部处置',
        'close': '阶段二 ①b：三条例入库，存量 external 引用闭合标 resolved-alias',
        'ocr': '阶段二 ①c：CDE 2 件扫描版 mineru 全文 OCR 替换部分文本层',
        'paozhi': '阶段二 ①d：浙江炮制规范 272 品种 docx 展开为独立文档',
        'paozhi_count': len(pzhz),
        'wenhao': '阶段二 ①e：药品进口管理办法文号补录（食药监总局 海关总署令第4号）',
        'scope_note': 'Lean 只保证参照图自洽，不保证抽取忠实；忠实性由 provenance 台账承担',
    },
}
json.dump(manifest, open(os.path.join(OUT,'manifest.json'),'w'), ensure_ascii=False, indent=1)

print('documents:', len(docs), '| articles:', len(all_articles), '| xrefs:', len(xrefs))
print('levels:', levels)
low = [(d['doc_id'], d['title'][:30], d['article_count'], d['text_chars']) for d in docs if d['level'] in ('法律','行政法规','部门规章') and (d['article_count'] or 0) < 15]
for x in low: print('LOW-ARTICLE:', x)
p4_levels = {d['level'] for d in docs if d.get('retrieved_at') == FETCH_DATE4}
print('phase4 levels:', sorted(p4_levels))
partial = [d['doc_id'] for d in docs if d.get('note')]
print('noted:', partial)