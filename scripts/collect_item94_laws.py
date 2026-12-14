#!/usr/bin/env python3
"""collect_item94_laws.py — 挂账清零 + 待采闭环（item 94 第二块）：
待采目标按件数优先补采（flk 官方通道），采到即闭合。

通道（沿用已探明路径）：flk.npc.gov.cn 检索 API（/law-search/search/list
searchType=1 精确）→ flfgDetails（ossFile）→ /law-search/download/pc?format=docx
→ 官方 docx 原文下载 → 条文级解析（与 build_drug_corpus 同构：第X条切分、
款/项/目）。省局/部委官网次之；反爬走 BrowserOS neo（本脚本不覆盖，
部委件采不到记台账）。

采不完的记台账如实报，不硬凑：部门规章（flk 无此档）、官网未达、
反爬未走 neo 的，逐法记「挂账原因」。

用法：python3 scripts/collect_item94_laws.py [--corpus ...] [--limit N]
      [--only 法名1,法名2] [--dry-run] [--prov-dir /tmp/item94/prov]
退出码 0 = 批次跑完（含挂账）。新增件码系：bcfl-NN（台账对照表见
checks/report-08.md 第二节）。
"""
import json
import os
import re
import sys
import io
import time
import zipfile
import hashlib
import argparse
import collections
import datetime
import urllib.request

HERE = os.path.dirname(os.path.abspath(__file__))
FLK = 'https://flk.npc.gov.cn'
H = {'User-Agent': 'Mozilla/5.0', 'Referer': FLK + '/',
     'Content-Type': 'application/json'}
TODAY = '2026-12-14'

CN = {'零': 0, '一': 1, '二': 2, '三': 3, '四': 4, '五': 5, '六': 6,
      '七': 7, '八': 8, '九': 9}
CNW = {'十': 10, '百': 100, '千': 1000}
ART_RE = re.compile(r'第([一二三四五六七八九十百零千]+)条')
ITEM_LINE = re.compile(r'^[（(][一二三四五六七八九十]{1,3}[）)]|^[0-9]{1,2}[.、．]')
ITEM_MARK = re.compile(r'[（(][一二三四五六七八九十]{1,3}[）)]|(?:(?:^|\n)[0-9]{1,2}[.、．])')


def cn2int(s):
    total, num = 0, 0
    for ch in s:
        if ch in CN:
            num = CN[ch]
        elif ch in CNW:
            w = CNW[ch]
            if num == 0:
                num = 1
            if w == 1000:
                total += num * w
                num = 0
            else:
                total += num * w
                num = 0
    return total + num


def art_index(no):
    m = ART_RE.fullmatch(no) or ART_RE.search(no)
    return cn2int(m.group(1)) if m else None


def split_paragraphs(body):
    paras = []
    for ln in body.split('\n'):
        s = ln.strip(' \u3000\t')
        if not s:
            continue
        if paras and ITEM_LINE.match(s):
            paras[-1] = paras[-1] + '\n' + s
        else:
            paras.append(s)
    return paras


def split_items(para):
    marks = list(ITEM_MARK.finditer(para))
    real = [m for m in marks if para[max(0, m.start() - 1):m.start()] != '第']
    if len(real) < 2:
        return None
    items = []
    for i, m in enumerate(real):
        start = m.start()
        end = real[i + 1].start() if i + 1 < len(real) else len(para)
        seg = para[start:end].strip(' \u3000\t')
        mk = m.group(0).strip(' \u3000\t')
        items.append({'item_no': mk, 'item_index': len(items) + 1,
                      'text': seg[len(mk):].strip(' \u3000\t')})
    return items or None


def split_articles(text):
    text = text.replace('\r', '')
    arts, cur_no, cur = [], None, []
    head = re.compile(r'^\s*(第[一二三四五六七八九十百零千]+条)')
    for ln in text.split('\n'):
        m = head.match(ln)
        if m:
            if cur_no:
                arts.append((cur_no, '\n'.join(cur).strip()))
            cur_no = m.group(1)
            rest = ln[m.end():].lstrip('\u3000 　')
            cur = [rest] if rest.strip() else []
        elif cur_no:
            cur.append(ln)
    if cur_no:
        arts.append((cur_no, '\n'.join(cur).strip()))
    return arts


def build_articles(doc_id, text):
    out = []
    seen = {}
    for i, (no, body) in enumerate(split_articles(text), 1):
        idx = art_index(no)
        k = seen.get(no, 0) + 1
        seen[no] = k
        a_id = '%s#A%03d' % (doc_id, idx if idx else i) + ('.%d' % k if k > 1 else '')
        paras = []
        for pi, ptext in enumerate(split_paragraphs(body), 1):
            items = split_items(ptext)
            pobjs = {'p_index': pi, 'text': ptext}
            if items:
                pobjs['items'] = items
            paras.append(pobjs)
        out.append({'art_id': a_id, 'doc_id': doc_id, 'article_no': no,
                    'art_index': idx, 'order': i, 'text': body,
                    'paragraphs': paras})
    return out


def docx_text(src):
    z = zipfile.ZipFile(io.BytesIO(src) if isinstance(src, (bytes, bytearray))
                        else open(src, 'rb'))
    xml = z.read('word/document.xml').decode('utf-8')
    out = []
    for p in re.findall(r'<w:p[ >].*?</w:p>', xml, re.S):
        t = ''.join(re.findall(r'<w:t[^>]*>([^<]*)</w:t>', p))
        if t.strip():
            out.append(t.strip())
    return '\n'.join(out)


def sha256_bytes(b):
    return hashlib.sha256(b).hexdigest()


def post(url, payload, timeout=30, retries=4):
    """flk 限速护栏：件间 1.5s + 307/5xx 退避重试（不绕过反爬，只等）。"""
    last = None
    for k in range(retries):
        try:
            req = urllib.request.Request(url, data=json.dumps(payload).encode(), headers=H)
            with urllib.request.urlopen(req, timeout=timeout) as r:
                return json.loads(r.read())
        except urllib.error.HTTPError as e:
            last = e
            if e.code not in (307, 429, 500, 502, 503):
                raise
            time.sleep(4 * (k + 1))
        except Exception as e:
            last = e
            time.sleep(2 * (k + 1))
    raise last


def get(url, timeout=60, raw=False, retries=3):
    last = None
    for k in range(retries):
        try:
            req = urllib.request.Request(url, headers=H)
            with urllib.request.urlopen(req, timeout=timeout) as r:
                b = r.read()
            return b if raw else json.loads(b)
        except Exception as e:
            last = e
            time.sleep(3 * (k + 1))
    raise last


def norm_title(t):
    t = re.sub(r'[（(][^）)]*[）)]', '', t)
    return t.replace('中华人民共和国', '').replace('《', '').replace('》', '').strip()


LEVEL_BY_FLXZ = {'法律': '法律', '行政法规': '行政法规', '地方性法规': '省级文件',
                 '自治条例和单行条例': '省级文件', '经济特区法规': '省级文件'}


def search_flk(name):
    """精确检索 → 行列表；退化：去国名前缀再精确。"""
    for q in [name, name.replace('中华人民共和国', '')]:
        try:
            d = post(FLK + '/law-search/search/list', {
                'searchRange': 1, 'sxrq': [], 'gbrq': [], 'sxx': [],
                'searchType': 1, 'xgzlSearch': False, 'searchContent': q,
                'pageNum': 1, 'pageSize': 10})
            rows = [r for r in d.get('rows', [])
                    if norm_title(re.sub(r"</?em[^>]*>", '', r['title'])) == norm_title(q)]
            if rows:
                return rows, q
        except Exception:
            pass
    return [], name


def pick_row(rows):
    """多行取现行有效/最近公布；行选择依据留证。"""
    def key(r):
        return (1 if r.get('sxx') == 3 else 0, r.get('gbrq') or '')
    return sorted(rows, key=key, reverse=True)[0]


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--corpus', default=os.path.join(HERE, '..', 'corpus', 'drug-reg-lean'))
    ap.add_argument('--limit', type=int, default=40)
    ap.add_argument('--only', default=None)
    ap.add_argument('--dry-run', action='store_true')
    ap.add_argument('--prov-dir', default='/tmp/item94/prov')
    args = ap.parse_args()
    C = os.path.abspath(args.corpus)
    os.makedirs(args.prov_dir, exist_ok=True)

    docs = {}
    for l in open(os.path.join(C, 'documents.jsonl'), encoding='utf-8'):
        d = json.loads(l)
        docs[d['doc_id']] = d
    refs = [json.loads(l) for l in open(os.path.join(C, 'xrefs.jsonl'), encoding='utf-8')]
    arts = [json.loads(l) for l in open(os.path.join(C, 'articles.jsonl'), encoding='utf-8')]

    # 待采目标：external/external-named 且 target_doc 为空
    pend = collections.Counter()
    pend_arts = collections.defaultdict(set)
    for x in refs:
        if x['status'] in ('external', 'external-named') and x.get('target_doc') is None:
            name = x.get('title_resolved') or x.get('target_title')
            if name:
                pend[name] += 1
                pend_arts[name].add(x['source_doc'])
    todo = sorted(pend.items(), key=lambda kv: -kv[1])
    if args.only:
        want = set(args.only.split(','))
        todo = [(k, v) for k, v in todo if k in want]

    print('待采目标 %d 法 / %d 处；本批处置前 %d 法' % (len(pend), sum(pend.values()), len(todo)))

    # 语料内同名闭合：法名规范化（去空白/书名号/括号/国名）后命中存量
    # 文档标题 → 不另采，直接归属修正闭合（如 84 号令换行伪影件）
    def nkey(t):
        return re.sub(r'[\s《》（）()]', '', (t or '').replace('中华人民共和国', ''))
    corpus_names = {}
    for did, d in docs.items():
        corpus_names.setdefault(nkey(d['title']), did)
    intra_closed = collections.Counter()
    remaining = []
    for name, cnt in todo:
        did = corpus_names.get(nkey(name))
        if did and did not in [c for c in []]:
            intra_closed[(name, did)] = cnt
        else:
            remaining.append((name, cnt))
    todo = remaining

    max_bcfl = 0
    for did in docs:
        if did.startswith('bcfl-'):
            max_bcfl = max(max_bcfl, int(did[5:]))
    seq = max_bcfl

    collected, backlog = [], []
    close_map = {}   # 法名照录/全称 → doc_id
    new_docs, new_arts = [], []

    for name, cnt in todo[:args.limit]:
        time.sleep(1.5)
        rows, q = search_flk(name)
        if not rows:
            backlog.append({'name': name, 'refs': cnt, 'docs': len(pend_arts[name]),
                            'reason': 'flk 精确检索未中（部门规章/地方件/名称差异）'})
            continue
        row = pick_row(rows)
        bbbs = row['bbbs']
        try:
            det = get(FLK + '/law-search/search/flfgDetails?bbbs=' + bbbs)
            data = det['data']
            dl = get(FLK + '/law-search/download/pc?format=docx&bbbs=' + bbbs)
            url = dl['data']['url']
            raw = get(url, timeout=120, raw=True)
        except Exception as e:
            backlog.append({'name': name, 'refs': cnt, 'docs': len(pend_arts[name]),
                            'reason': 'flk 命中但取件失败：%s' % str(e)[:80]})
            continue
        try:
            text = docx_text(raw)
            a_list = build_articles('TMP', text)
        except Exception as e:
            backlog.append({'name': name, 'refs': cnt, 'docs': len(pend_arts[name]),
                            'reason': 'docx 解析失败：%s' % str(e)[:80]})
            continue
        if len(a_list) < 3:
            backlog.append({'name': name, 'refs': cnt, 'docs': len(pend_arts[name]),
                            'reason': 'docx 解析条数 %d < 3（非条文级文本）' % len(a_list)})
            continue
        seq += 1
        doc_id = 'bcfl-%02d' % seq
        flxz = data.get('flxz') or row.get('flxz') or ''
        level = LEVEL_BY_FLXZ.get(flxz, '省级文件')
        title = re.sub(r"</?em[^>]*>", '', row['title'])
        sxrq = row.get('sxrq')
        validity = '现行有效'
        note_parts = []
        if level != flxz and flxz:
            note_parts.append('层级照录：%s（flk 档 %s）' % (title and flxz, flxz))
        if sxrq and sxrq > TODAY:
            validity = '尚未生效'
        for a in a_list:
            a['doc_id'] = doc_id
            a['art_id'] = a['art_id'].replace('TMP#', doc_id + '#')
        prov = os.path.join(args.prov_dir, doc_id)
        os.makedirs(prov, exist_ok=True)
        open(os.path.join(prov, 'source.docx'), 'wb').write(raw)
        json.dump({'search_query': q, 'row': row, 'bbbs': bbbs,
                   'oss': data.get('ossFile'), 'docx_sha256': sha256_bytes(raw)},
                  open(os.path.join(prov, 'flk_prov.json'), 'w'),
                  ensure_ascii=False, indent=1)
        drec = {
            'doc_id': doc_id, 'title': title, 'doc_no': None, 'level': level,
            'issuer': row.get('zdjgName') or data.get('zdjgName'),
            'publish_date': row.get('gbrq'), 'effective_date': sxrq,
            'expire_date': None, 'validity': validity,
            'source_url': FLK + '/detail2.html?bbbs=' + bbbs,
            'retrieved_at': TODAY,
            'retrieval': 'flk.npc.gov.cn 检索 API + 官方 docx 下载（item 94 待采补采）',
            'source_sha256': sha256_bytes(raw),
            'full_text': text, 'text_chars': len(text),
            'full_text_sha256': sha256_bytes(text.encode('utf-8')),
            'article_count': len(a_list),
            'openlaw_law_id': bbbs,
        }
        if note_parts:
            drec['note'] = '；'.join(note_parts)
        new_docs.append(drec)
        new_arts.extend(a_list)
        collected.append({'doc_id': doc_id, 'name': name, 'title': title,
                          'level': level, 'refs': cnt,
                          'docs': len(pend_arts[name]), 'articles': len(a_list),
                          'flxz': flxz, 'bbbs': bbbs})
        close_map[name] = doc_id
        # 同体异写一并闭合（照录名/特定化全称/去国名）
        for alt in {name, title}:
            close_map.setdefault(alt, doc_id)
        print('  采 %s ← %s（%s，%d 条，引 %d 处/%d 件）'
              % (doc_id, title, flxz, len(a_list), cnt, len(pend_arts[name])))

    # 挂账：limit 之外 + 检索未中/取件失败
    for name, cnt in todo[args.limit:]:
        backlog.append({'name': name, 'refs': cnt, 'docs': len(pend_arts[name]),
                        'reason': 'limit 外未采（按件数序顺延）'})

    # 闭合 xrefs：补采件 + 语料内同名
    closed = 0
    own_by = collections.defaultdict(set)
    for a in new_arts:
        own_by[a['doc_id']].add(a['article_no'])
    for did in set(d for _, d in intra_closed):
        own_by[did] = {a['article_no'] for a in arts if a['doc_id'] == did}
    close_map = dict(close_map)
    for (name, did), _ in intra_closed.items():
        close_map.setdefault(name, did)
    for x in refs:
        if x['status'] not in ('external', 'external-named') or x.get('target_doc'):
            continue
        name = x.get('title_resolved') or x.get('target_title')
        did = close_map.get(name)
        if not did:
            continue
        nn = x['target_article_no']
        exists = nn in own_by.get(did, set())
        x['target_doc'] = did
        x['status'] = 'resolved-alias'
        x['target_exists'] = exists
        x['attrib'] = ('item94-语料内同名闭合' if (name, did) in intra_closed
                       else 'item94-待采补采闭合')
        closed += 1

    print('语料内同名闭合：%d 法 / %d 处' % (len(intra_closed), sum(intra_closed.values())))
    for (name, did), cnt in intra_closed.most_common():
        print('  %s → %s（%d 处）' % (name, did, cnt))

    print('采 %d 法 / 挂账台账 %d 法；闭合 xrefs %d 处' % (len(collected), len(backlog), closed))
    json.dump({'collected': collected, 'backlog': backlog, 'closed': closed},
              open(os.path.join(args.prov_dir, 'batch_ledger.json'), 'w'),
              ensure_ascii=False, indent=1)

    if args.dry_run:
        print('（干跑：不写语料）')
        return 0

    # 写盘：追加 documents/articles，重写 xrefs，更新 manifest
    with open(os.path.join(C, 'documents.jsonl'), 'a', encoding='utf-8') as f:
        for d in new_docs:
            f.write(json.dumps(d, ensure_ascii=False) + '\n')
    with open(os.path.join(C, 'articles.jsonl'), 'a', encoding='utf-8') as f:
        for a in new_arts:
            f.write(json.dumps(a, ensure_ascii=False) + '\n')
    with open(os.path.join(C, 'xrefs.jsonl'), 'w', encoding='utf-8') as f:
        for x in refs:
            f.write(json.dumps(x, ensure_ascii=False) + '\n')

    man_p = os.path.join(C, 'manifest.json')
    m = json.load(open(man_p, encoding='utf-8'))
    m['counts']['documents'] += len(new_docs)
    m['counts']['articles'] += len(new_arts)
    lv = collections.Counter(d['level'] for d in new_docs)
    for k, v in lv.items():
        m['counts']['levels'][k] = m['counts']['levels'].get(k, 0) + v
    m['counts']['article_docs'] = m['counts'].get('article_docs', 0) + len(new_docs)
    m['generated_at'] = datetime.datetime.now(datetime.timezone.utc).strftime('%Y-%m-%dT%H:%M:%SZ')
    for fn in ['documents.jsonl', 'articles.jsonl', 'xrefs.jsonl']:
        raw = open(os.path.join(C, fn), 'rb').read()
        meta = m['files'][fn]
        meta['sha256'] = sha256_bytes(raw)
        meta['bytes'] = len(raw)
        meta['records'] = sum(1 for _ in open(os.path.join(C, fn), encoding='utf-8'))
    json.dump(m, open(man_p, 'w', encoding='utf-8'), ensure_ascii=False, indent=1)
    print('语料 %d 件 / %d 条；manifest 恒等式更新' % (m['counts']['documents'],
                                                       m['counts']['articles']))
    return 0


if __name__ == '__main__':
    sys.exit(main())
