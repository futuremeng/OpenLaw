#!/usr/bin/env python3
# 药监法规 Lean 化·阶段一语料层构建器（corpus/drug-reg-lean 唯一代码路径）。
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

def docx_text(path):
    z = zipfile.ZipFile(path)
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
]:
    raw = open(os.path.join(DATA, path), 'rb').read()
    text = docx_text(os.path.join(DATA, path))
    laws.append({
        'doc_id': doc_id, 'title': title, 'doc_no': {
            'ypfl-2019': '主席令第三十一号', 'ypmfl-2019': '主席令第三十一号',
            'ypstl-2002': '国务院令第360号（2019-03-02 国务院令第709号修订）',
            'ypstl-2026': '国务院令（2026 修订）'}[doc_id],
        'level': '法律' if doc_id.startswith('yp') and 'stl' not in doc_id else '行政法规',
        'issuer': '全国人民代表大会常务委员会' if doc_id.startswith(('ypfl','ypmfl')) else '国务院',
        'publish_date': pub, 'effective_date': eff, 'expire_date': exp, 'validity': validity,
        'source_url': url, 'retrieved_at': FETCH_DATE,
        'retrieval': 'flk.npc.gov.cn 批量下载 docx（站内官方原文，本地存量 OpenLawData/docx/）',
        'source_sha256': sha256_bytes(raw), 'source_file': path,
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
    ('nmpa_b1e4e863c4d3e7c2','药品进口管理办法','2004-01-01',None),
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
    att = g['attachments'][0] if g['attachments'] else {}
    partial = len(text) < 4000 and att.get('bytes',0) > 100000
    cde.append({
        'doc_id': 'cde-' + code[:8], 'title': g['title'], 'doc_no': None,
        'level': '指导原则', 'issuer': '国家药监局药审中心（CDE）',
        'publish_date': '%s-%s-%s' % (g['issueDate'][:4], g['issueDate'][4:6], g['issueDate'][6:8]),
        'effective_date': None, 'expire_date': None,
        'validity': g['revision'], 'note': '图文混排 PDF，文本层部分缺失，OCR 遗留阶段二' if partial else None,
        'source_url': g['detail_url'], 'retrieved_at': FETCH_DATE,
        'retrieval': 'cde.org.cn 指导原则专栏 API + 附件直下（PDF/doc）',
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

# ================= 组装 =================
os.makedirs(os.path.join(OUT, 'checks'), exist_ok=True)
docs = laws + rules + cde + prov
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
            sections = re.split(r'(?m)^(?=[一二三四五六七八九十]{1,3}、)', text)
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
}
doc_by_id = {d['doc_id']: d for d in docs}

# ================= 交叉引用 =================
xrefs = []
xr_seen = set()
BRACKET_ART = re.compile(r'《([^《》]{2,40})》\s*(第[一二三四五六七八九十百零千]+条)((?:[、，,]\s*(?:第[一二三四五六七八九十百零千]+条))*)')
THISLAW = re.compile(r'(?:本办法|该办法|本细则|本法|该法)((?:第[一二三四五六七八九十百零千]+条)(?:[、，,]\s*(?:第[一二三四五六七八九十百零千]+条))*)')
NAMED_ART = re.compile(r'(?:中华人民共和国)?(药品管理法实施条例|药品管理法|疫苗管理法|医疗器械监督管理条例)((?:第[一二三四五六七八九十百零千]+条)(?:[、，,](?:第[一二三四五六七八九十百零千]+条))*)')
BARE_ART = re.compile(r'(?<![》])第([一二三四五六七八九十百零千]+)条')
KWMAP = {'药品管理法实施条例':'ypstl-2026','药品管理法':'ypfl-2019','疫苗管理法':'ypmfl-2019','医疗器械监督管理条例':None}
for a in all_articles:
    doc = doc_by_id[a['doc_id']]
    text = a['text']
    for m in NAMED_ART.finditer(text):
        name = m.group(1)
        refs = re.findall(r'第[一二三四五六七八九十百零千]+条', m.group(2))
        target = KWMAP[name]
        own = {x['article_no'] for x in all_articles if x['doc_id']==a['doc_id'] and x['article_no']}
        # 3-3 E3：法名已特定且语料外 → external-named，不再回落本文条号判 intra
        for tno in refs:
            if target is None:
                status = 'external-named'
            elif target == a['doc_id'] and tno in own:
                status = 'intra-resolved'
            else:
                status = 'resolved-alias'
            tt = target or a['doc_id']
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
        # 3-3 E1：raw 照录——首项带原文前缀（本办法/本细则/该法…），
        # 并称拆条后非首项 raw = 原文「第X条」逐字片段，不合成「本法+条号」
        whole = m.group(0)
        prefix = re.match(r'[^第]*', whole).group(0)
        for i, tno in enumerate(re.findall(r'第[一二三四五六七八九十百零千]+条', m.group(1))):
            key = (a['art_id'], 'thislaw', tm or '?', tno)
            if key in xr_seen: continue
            xr_seen.add(key)
            own = {x['article_no'] for x in all_articles if x['doc_id']==a['doc_id'] and x['article_no']}
            st = 'intra-resolved' if (target == a['doc_id'] and tno in own) else ('resolved-alias' if target else 'unresolved-thislaw')
            if target == a['doc_id'] and tno not in own: st = 'intra-dangling'
            tobj = next((x for x in all_articles if x['doc_id']==target and x['article_no']==tno), None) if target else None
            raw = (prefix + tno) if i == 0 else tno
            xrefs.append({'source_art': a['art_id'], 'source_doc': a['doc_id'], 'raw': raw,
                          'target_title': tm, 'target_doc': target, 'target_article_no': tno,
                          'status': st, 'target_exists': bool(tobj) if target else None})
    thislaw_spans = [(mm.start(), mm.end()) for mm in THISLAW.finditer(text)]
    bracket_spans = [(mm.start(), mm.end()) for mm in BRACKET_ART.finditer(text)]
    for m in BRACKET_ART.finditer(text):
        # 3-3 E1/E2：条号取原文逐字捕获组，不再包壳「第第X条条」；
        # target_exists 按规范形计算；首项 raw = 原文《名》+首条号逐字切片
        whole = m.group(0)
        first_tno = m.group(2)
        pre = re.match(r'《[^《》]*》\s*', whole).group(0)
        refs = [first_tno] + re.findall(r'第[一二三四五六七八九十百零千]+条', m.group(3) or '')
        raws = [pre + first_tno] + refs[1:]
        tname = norm_title(m.group(1))
        hits = title_map.get(tname)
        if hits:
            target = sorted(hits)[0]
            # 选与引用文档同代/现行版本
            status = 'resolved'
        else:
            for kw, did in list(KWMAP.items()):
                if kw in tname:
                    target = did
                    # 3-3 E3：法名已特定且语料外 → external-named（原误标 resolved-alias）
                    status = 'external-named' if did is None else 'resolved-alias'
                    break
            else:
                target, status = None, 'external'
        # 3-3 E4：短形法名按上下文特定化全称（新字段 title_resolved，条件附加，
        # 接口 A 8 字段冻结只加不改；简称照录在 target_title/raw 不动）
        title_resolved = None
        _short = re.fullmatch(r'(条例|办法|细则|规定|规程|规范|指南)', tname.strip())
        if _short:
            # 特定化须同后缀族：《条例》→ 上下文最近的《X条例》，不得跨到《X办法》
            _suf = _short.group(1)
            back_names = re.findall(r'《([^《》\n]{4,40})》', text[:m.start()])
            full = [nm for nm in reversed(back_names)
                    if nm.endswith(_suf) and len(nm) > len(_suf)]
            if full:
                title_resolved = full[0]
        own = {x['article_no'] for x in all_articles if x['doc_id']==a['doc_id'] and x['article_no']}
        for tno, raw in zip(refs, raws):
            key = (a['art_id'], 'bracket', m.group(1), tno)
            if key in xr_seen: continue
            xr_seen.add(key)
            if target and target == a['doc_id'] and tno in own:
                status = 'intra-resolved'
            tobj = next((x for x in all_articles if x['doc_id']==target and x['article_no']==tno), None) if target else None
            xrefs.append({'source_art': a['art_id'], 'source_doc': a['doc_id'], 'raw': raw,
                          'target_title': m.group(1), 'target_doc': target, 'target_article_no': tno,
                          'status': status, 'target_exists': bool(tobj) if status.startswith('resolved') or status=='resolved-alias' else None,
                          **({'title_resolved': title_resolved} if title_resolved else {})})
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
        xrefs.append({'source_art': a['art_id'], 'source_doc': a['doc_id'], 'raw': no,
                      'target_title': None, 'target_doc': a['doc_id'], 'target_article_no': no,
                      'status': 'intra-resolved' if no in own else 'intra-dangling', 'target_exists': no in own,
                      **({'suggest_doc': sug} if sug else {})})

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
manifest = {
    'dataset': 'drug-reg-lean-corpus',
    'title': '中国药监法规 Lean 化·阶段一语料层',
    'version': '1',
    'generated_at': datetime.datetime.utcnow().strftime('%Y-%m-%dT%H:%M:%SZ'),
    'generator': '/tmp/drug/build_corpus.py（本仓 scripts/build_drug_corpus.py 可复跑）',
    'scope': 'public',
    'source': {
        'flk': 'https://flk.npc.gov.cn（法律/行政法规，官方 docx 存量）',
        'nmpa': 'NMPA 官网规章栏目 + samr 外链（部门规章，经 OpenLaw nbmgzh 通道）',
        'cde': 'https://www.cde.org.cn 指导原则专栏',
        'provincial': '江苏 da.jiangsu.gov.cn / 广东 mpa.gd.gov.cn / 山东 mpa.shandong.gov.cn / 四川 yjj.sc.gov.cn / 浙江 mpa.zj.gov.cn',
    },
    'counts': {
        'documents': len(docs),
        'articles': len(all_articles),
        'xrefs': len(xrefs),
        'levels': levels,
        'article_docs': sum(1 for d in docs if d['level'] in ('法律','行政法规','部门规章')),
        'guideline_docs': sum(1 for d in docs if d['level']=='指导原则'),
        'provincial_docs': sum(1 for d in docs if d['level']=='省级文件'),
    },
    'files': files,
    'numbering': {
        'article': '第X条 按原文照录；art_index 为中文数字换算值',
        'paragraph': '款无编号，p_index 为位置序号（1 起）',
        'item': '项/目按原文标记（（一）/1.），item_index 为出现序号',
        'section': '指导原则与省级文件无条结构，按 一、二、… 节切分（art_id 后缀 S）',
    },
}
json.dump(manifest, open(os.path.join(OUT,'manifest.json'),'w'), ensure_ascii=False, indent=1)

print('documents:', len(docs), '| articles:', len(all_articles), '| xrefs:', len(xrefs))
print('levels:', levels)
low = [(d['doc_id'], d['title'][:30], d['article_count'], d['text_chars']) for d in docs if d['level'] in ('法律','行政法规','部门规章') and (d['article_count'] or 0) < 15]
for x in low: print('LOW-ARTICLE:', x)
partial = [d['doc_id'] for d in docs if d.get('note')]
print('noted:', partial)