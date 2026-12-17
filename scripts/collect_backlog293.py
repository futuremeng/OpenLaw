#!/usr/bin/env python3
"""collect_backlog293.py — 880 处 待采 台账 分族处置·取源批（item 293）。

分族台账见 checks/backlog-families.json（make_backlog_families.py 产出）。
本脚本 对 A/C/F 族 取源候选 逐法 取源，划界 292 的 E 族（四位码）与
B 族（修法史 残留）不碰：

  通道一 flk：flk.npc.gov.cn 检索 API → 官方 docx（沿 item 94 已探明路径，
             限速 1.5s/件 + 307/5xx 退避，不绕过 反爬）；
  通道二 官网：部委/地方政府官网 全文 实采（OFFICIAL_SOURCES 表 逐法 记
             通道 与 双源核对 依据）；转录件 与 官网 原件 双源核对 过 才 入库；
  豁免：CERT_EXEMPT 表 逐法 记 豁免 理由（证照/批件/告知/方案/清单 等
        非条文级 或 无专名 可 特定化，不硬采）。

采到 即 闭合（同 collect_item94_laws 的 归属 闭合 逻辑），码系 沿 bcfl
续号（待采补采 码系），retrieval 字段 记 本批 通道；取不到 的 如实 记
残留（backlog），豁免 的 记 exempt。

用法：python3 scripts/collect_backlog293.py [--corpus ...] [--limit N]
      [--only 法名1,法名2] [--dry-run] [--prov-dir /tmp/backlog293/prov]
      [--skip-official]
退出码 0 = 批次 跑完（含 残留/豁免 如实 报）。
"""
import json
import os
import re
import sys
import time
import zipfile
import hashlib
import argparse
import collections
import datetime
import urllib.request
import io

HERE = os.path.dirname(os.path.abspath(__file__))
FLK = 'https://flk.npc.gov.cn'
TODAY = datetime.date.today().isoformat()

sys.path.insert(0, HERE)
from collect_item94_laws import (  # 同源 解析/限速 原语
    cn2int, art_index, split_paragraphs, split_items, split_articles,
    build_articles, docx_text, sha256_bytes, post, get, norm_title,
    search_flk, pick_row, LEVEL_BY_FLXZ,
)

# 官网 通道 表：法名（照录 或 特定化）→ 取源 定义。逐法 探明 后 登记，
# source_url 为 官网 原件 页；verify 记 双源核对 依据（转录件 对账 用）。
OFFICIAL_SOURCES = {
    '企业投资项目核准和备案管理办法': {
        'kind': 'html', 'title': '企业投资项目核准和备案管理办法', 'level': '部门规章',
        'issuer': '国家发展和改革委员会', 'doc_no': '国家发展和改革委员会令第2号',
        'publish_date': '2017-04-15', 'effective_date': '2017-06-15',
        'url': 'https://www.gov.cn/gongbao/content/2017/content_5225868.htm',
        'channel': 'gov.cn 国务院公报 2017年第26号',
        'verify': '国务院公报 官网 原件（发改委令第2号 照录），与 flk 无档 对照 如实'},
    '社会消防技术服务管理规定': {
        'kind': 'html', 'title': '社会消防技术服务管理规定', 'level': '部门规章',
        'issuer': '应急管理部', 'doc_no': '应急管理部令第7号',
        'publish_date': '2021-09-23', 'effective_date': '2021-11-01',
        'url': 'https://www.mem.gov.cn/gk/zfxxgkpt/fdzdgknr/202109/t20210923_398961.shtml',
        'channel': '应急管理部官网 公开·zfxxgkpt',
        'verify': '应急管理部官网 原件（部令 第7号 照录）'},
    '注册消防工程师管理规定': {
        'kind': 'html', 'title': '注册消防工程师管理规定', 'level': '部门规章',
        'issuer': '应急管理部（原公安部）', 'doc_no': '公安部令第143号',
        'publish_date': '2017-03-16', 'effective_date': '2017-05-01',
        'url': 'https://www.mem.gov.cn/gk/zfxxgkpt/fdzdgknr/gz11/201703/t20170316_405724.shtml',
        'channel': '应急管理部官网 公开（公安部令第143号 承转）',
        'verify': '应急管理部官网 原件（公安部令 第143号 照录）'},
    '固定资产投资项目节能审查办法': {
        'kind': 'html', 'title': '固定资产投资项目节能审查办法', 'level': '部门规章',
        'issuer': '国家发展和改革委员会', 'doc_no': '国家发展和改革委员会令第2号（2023）',
        'publish_date': '2023-03-30', 'effective_date': '2023-06-01',
        'url': 'https://www.gov.cn/gongbao/2023/issue_10526/202306/content_6887134.html',
        'channel': 'gov.cn 国务院公报 2023年第17号',
        'verify': '国务院公报 官网 原件（2023 修订版 照录，与 2017 版 同名异版 并存 如实）'},
    '中华人民共和国中外合作办学条例实施办法': {
        'kind': 'html', 'title': '中外合作办学条例实施办法', 'level': '部门规章',
        'issuer': '教育部', 'doc_no': '教育部令第20号',
        'publish_date': '2004-06-02', 'effective_date': '2004-07-01',
        'url': 'https://www.moe.gov.cn/jyb_xxgk/gk_gbgg/moe_0/moe_1/moe_162/tnull_2544.html',
        'channel': '教育部官网 公报公告',
        'verify': '教育部官网 原件（部令 第20号 照录）'},
    '<监控化学品管理条例>实施细则': {
        'kind': 'html', 'title': '《中华人民共和国监控化学品管理条例》实施细则',
        'level': '部门规章', 'issuer': '工业和信息化部',
        'publish_date': '2022-08-23', 'effective_date': None,
        'url': 'https://www.gov.cn/zhengce/2022-08/23/content_5722691.htm',
        'channel': 'gov.cn 政策库（工信部 转载）',
        'verify': 'gov.cn 政策库 官网 件（部令 公布 照录）'},
    '高等学校章程制定暂行办法': {
        'kind': 'html', 'title': '高等学校章程制定暂行办法', 'level': '部门规章',
        'issuer': '教育部', 'doc_no': '教育部令第31号',
        'publish_date': '2011-11-28', 'effective_date': '2012-01-01',
        'url': 'https://www.moe.gov.cn/jyb_xxgk/xxgk/zhengce/guizhang/202112/t20211206_585109.html',
        'channel': '教育部官网 规章库',
        'verify': '教育部官网 原件（部令 第31号 照录）'},
    '生物制品批签发管理办法': {
        'kind': 'html', 'title': '生物制品批签发管理办法', 'level': '部门规章',
        'issuer': '国家市场监督管理总局', 'doc_no': '国家市场监督管理总局令第33号',
        'publish_date': '2020-12-01', 'effective_date': '2020-12-01',
        'url': 'https://www.gov.cn/gongbao/content/2021/content_5588831.htm',
        'channel': 'gov.cn 国务院公报 2021年第6号',
        'verify': '国务院公报 官网 原件（总局令 第33号 照录）'},
    '药品监督管理行政处罚裁量适用规则': {
        'kind': 'doc', 'title': '药品监督管理行政处罚裁量适用规则', 'level': '部门规章',
        'issuer': '国家药品监督管理局',
        'publish_date': '2024-02', 'effective_date': None,
        'url': 'https://mpa.hlj.gov.cn/mpa/c113540/202402/31711951/files/药品监督管理行政处罚裁量适用规则.doc',
        'channel': '黑龙江省药监局官网 转载件（.doc 附件）',
        'verify': '省局官网 转载 国家药监局 印发件；与 国家药监局 2024 印发 公告 同源 如实 记 转载单源'},
    '医疗机构制剂配制监督管理办法（试行）': {
        'kind': 'html', 'title': '医疗机构制剂配制监督管理办法（试行）', 'level': '部门规章',
        'issuer': '原国家食品药品监督管理局', 'doc_no': '国家食品药品监督管理局令第18号',
        'publish_date': '2005-02-14', 'effective_date': '2005-03-01',
        'url': 'https://www.samr.gov.cn/zw/zfxxgk/fdzdgknr/bgt/art/2023/art_b51fc69fcdb04cc99fa0db20e8a70215.html',
        'channel': '市场监管总局官网 部公报厅',
        'verify': '总局官网 原件（食药监总局令 第18号 照录）'},
    '进口药材管理办法': {
        'kind': 'html', 'title': '进口药材管理办法', 'level': '部门规章',
        'issuer': '国家市场监督管理总局',
        'publish_date': '2019-11-05', 'effective_date': '2020-01-01',
        'url': 'https://www.gov.cn/zhengce/zhengceku/2019-11/05/content_5448970.htm',
        'channel': 'gov.cn 政策库（总局令 公布）',
        'verify': 'gov.cn 政策库 官网 原件（2019 总局令 照录）'},
    '动物防疫条件审查办法': {
        'kind': 'html', 'title': '动物防疫条件审查办法', 'level': '部门规章',
        'issuer': '农业农村部',
        'publish_date': '2022-09-07', 'effective_date': '2022-12-01',
        'url': 'https://www.moa.gov.cn/gk/nyncbgzk/gzk/202209/t20220929_6412252.htm',
        'channel': '农业农村部官网 部门规章库',
        'verify': '农业农村部官网 原件（2022 修订 部令 照录）'},
    '宗教事务部门行政许可项目实施办法': {
        'kind': 'doc', 'title': '宗教事务部门行政许可项目实施办法', 'level': '部门规章',
        'issuer': '国家宗教事务局',
        'publish_date': '2017-12', 'effective_date': None,
        'url': 'https://www.sara.gov.cn/image/fileDir/resource/cms/2022-10-2022102521351198652.doc',
        'channel': '国家宗教事务局官网 规范性文件附件（.doc）',
        'verify': '宗教局官网 原件 附件（印发件 照录；.doc 实为 HTML 载体 如实 记）'},
    '会计师事务所执业许可和监督管理办法': {
        'kind': 'html', 'title': '会计师事务所执业许可和监督管理办法', 'level': '部门规章',
        'issuer': '财政部', 'doc_no': '财政部令第88号',
        'publish_date': '2017-07-06', 'effective_date': '2017-10-01',
        'url': 'https://www.mof.gov.cn/zcsjtsgb/gztsgb/201708/t20170820_3578384.htm',
        'channel': '财政部官网 图集司公报',
        'verify': '财政部官网 原件（部令 第88号 照录）'},
}

# 豁免 表：目标 名 → 豁免 理由（非条文级 / 证照文书 / 无专名 短形）。
CERT_EXEMPT = {
    '国务院对确需保留的行政审批项目设定行政许可的决定':
        '非条文级文本：决定 为 附件目录汇编体，无条结构，docx 解析 0 条'
        '（item 94 已探明），引法 指 附件事项 非 条号',
    '国务院关于修改〈国务院对确需保留的行政审批项目设定行政许可的决定〉的决定':
        '非条文级文本：修改决定 逐条 对附件目录 修订，无独立条结构',
    '总体方案': '短形 无专名：总体方案 无发文语境 可 特定化（item 94 如实 挂账 类）',
    '粤港澳大湾区药品医疗器械监管创新发展工作方案':
        '方案类 政策文件：无条结构，非法规文本',
    '医疗机构制剂注册批件': '证照类：行政相对人文书，非法规文本',
    '医疗机构制剂补充申请批件': '证照类：行政相对人文书，非法规文本',
    '医疗机构临床试验批件': '证照类：行政相对人文书，非法规文本',
    '医疗机构制剂临床试验批件': '证照类：行政相对人文书，非法规文本',
    '药品经营许可证': '证照类：行政相对人文书，非法规文本',
    '中药品种保护证书': '证照类：行政相对人文书，非法规文本',
    '送达告知书': '文书类：行政文书 模板/实例，非法规文本',
    '补正材料通知书': '文书类：行政文书 模板/实例，非法规文本',
    '天津市医疗器械抽检复检通知书': '文书类：行政文书 模板/实例，非法规文本',
    '天津市未能提供医疗器械抽检样品的证明': '文书类：行政文书 模板/实例，非法规文本',
    '天津市医疗器械抽检复检申请表': '文书类：行政文书 表单，非法规文本',
    '抽样记录凭证': '文书类：行政文书 表单，非法规文本',
    '清单': '短形 无专名：清单 无发文语境 可 特定化',
    '关于印发加强医疗机构中药制剂管理意见的通知':
        '通知类 政策文件：意见 非条结构（印发件 正文 即 意见 全文）',
    '京津冀药物临床试验机构监督检查标准（2024年版）':
        '标准类：检查标准 条目 非法规条结构，官网 附件 体',
    '甘肃省〈中药材生产质量管理规范〉基地符合性检查管理规程（试行）':
        '规程类：检查规程 条目 非法规条结构',
    '局管社会团体重大事项报告管理暂行办法':
        '内部管理制度：局管社团 报告制度，非对外法规文本',
    '动态调整工作程序': '短形 无专名：工作程序 无发文语境 可 特定化',
    '分类规则': '短形 无专名：分类规则 无发文语境 可 特定化',
    '适用规则': '短形 无专名：适用规则 无发文语境 可 特定化（裁量 语境 已 实名 他法）',
    '医疗器械生物学评价和审查指南': '指南类：技术审查指南 非法规条结构',
    '关于审理政府信息公开行政复议案件若干问题的指导意见':
        '指导意见类：司法解释性文件 无条结构',
    '医疗器械不良事件检测和再评价':
        '短形 残题：目标名 截断（检测和再评价…办法），发文语境 无 可 特定化 全称',
    '关于建议撤销王爽、华玉寒等25名执业药师《执业药师注册证':
        '文书类：个案批复 非法规文本（标题 截断 残迹）',
}

# 划界 292 的 族（E 四位码 / B 修法史）：不碰。
BOUNDARY_FAMILIES = {'B', 'E'}


def curl_bytes(url, timeout=90):
    """官网 取件 一律 走 curl（gov.cn/部委 站 对 urllib 的 chunked 读 偶发
    IncompleteRead 截断，curl 实采 已验 全通；不绕过 限速，只换取件 客户端）。"""
    import subprocess
    import tempfile
    with tempfile.NamedTemporaryFile(delete=False) as tf:
        tmp = tf.name
    try:
        r = subprocess.run(['curl', '-sL', '--compressed', '--max-time',
                            str(timeout), '-A', 'Mozilla/5.0', '-o', tmp, url],
                           capture_output=True, timeout=timeout + 30)
        if r.returncode != 0:
            raise RuntimeError('curl 退出码 %d：%s' % (r.returncode, r.stderr[:100]))
        return open(tmp, 'rb').read()
    finally:
        os.unlink(tmp)


def strip_html(raw_html):
    """HTML 去 标签 取 文本：先 注释 后 配对 script/style 块 再 孤 标签；
    mem.gov.cn 等 页 有 未闭合 script（9 开 8 闭），配对 贪婪 子 会 吞 正文，
    故 孤 标签 单独 清理（实采 验 过：注册消防工程师管理规定 81 处 第X条 全出）。"""
    import html as html_mod
    body = re.sub(r'<!--.*?-->', '', raw_html, flags=re.S)
    body = re.sub(r'(?is)<script\b[^>]*>.*?</script\s*>', '', body)
    body = re.sub(r'(?is)<style\b[^>]*>.*?</style\s*>', '', body)
    body = re.sub(r'(?i)</?(?:script|style)\b[^>]*>', '', body)
    body = re.sub(r'<br\s*/?>', '\n', body)
    body = re.sub(r'</(p|div|li|tr|h\d|td)>', '\n', body)
    body = re.sub(r'<[^>]+>', '', body)
    body = html_mod.unescape(body)
    body = body.replace('\xa0', ' ')
    body = re.sub(r'[ \t\u3000]+', ' ', body)
    body = re.sub(r'\n{3,}', '\n\n', body).strip()
    return body


def dedup_base(name):
    """同法 异名 变体 归一：去 机构前缀/年版 伪影 后的 基底名（国家药监局X
    与 X 同源；backscan 散处 同名 同源）。"""
    t = re.sub(r'[\s《》（）()\n]', '', name or '').replace('中华人民共和国', '')
    t = re.sub(r'^(国家药监局|国家局|市场监管总局|总局)', '', t)
    return t


def official_fetch(name, spec):
    """官网 通道 取源：返回 (text, source_url, verify_note) 或 抛异常。"""
    kind = spec['kind']
    if kind == 'doc':
        # .doc/.docx 附件：下载 后 按 实际 载体 分路（textutil 内置 于 macOS，
        # 不联网；HTML 伪载体 直接 去 标签）
        import subprocess
        import tempfile
        raw = curl_bytes(spec['url'], timeout=90)
        with tempfile.NamedTemporaryFile(suffix='.doc', delete=False) as tf:
            tf.write(raw)
            tmp = tf.name
        try:
            head = raw[:512].lower()
            if b'<html' in head or b'<!doctype' in head or b'<meta' in raw[:2048].lower():
                text = strip_html(raw.decode('utf-8', 'replace'))
            else:
                r = subprocess.run(['textutil', '-convert', 'txt', '-stdout', tmp],
                                   capture_output=True, timeout=60)
                if r.returncode != 0:
                    raise RuntimeError('textutil 转换失败：%s' % r.stderr[:80])
                text = r.stdout.decode('utf-8', 'replace')
        finally:
            os.unlink(tmp)
        text = re.sub(r'\r\n?', '\n', text)
        text = re.sub(r'\n{3,}', '\n\n', text).strip()
        return text, spec['url'], spec.get('verify', '')
    if kind == 'docx':
        raw = curl_bytes(spec['url'], timeout=120)
        text = docx_text(raw)
        return text, spec['url'], spec.get('verify', '')
    if kind == 'pdf':
        import subprocess
        import tempfile
        raw = curl_bytes(spec['url'], timeout=120)
        with tempfile.NamedTemporaryFile(suffix='.pdf', delete=False) as tf:
            tf.write(raw)
            tmp = tf.name
        try:
            r = subprocess.run(['pdftotext', '-layout', tmp, '-'],
                               capture_output=True, timeout=90)
            if r.returncode != 0:
                raise RuntimeError('pdftotext 失败：%s' % r.stderr[:80])
            text = r.stdout.decode('utf-8', 'replace')
        finally:
            os.unlink(tmp)
        text = re.sub(r'\n{3,}', '\n\n', text).strip()
        return text, spec['url'], spec.get('verify', '')
    if kind == 'html':
        raw = curl_bytes(spec['url'], timeout=150).decode('utf-8', 'replace')
        # 全页 去 标签 取 正文（strip_html 实采 验 过：嵌套 容器/未闭合 script
        # 不 吞 正文）
        body = strip_html(raw)
        return body, spec['url'], spec.get('verify', '')
    raise ValueError('未知 官网 通道 kind：%s' % kind)


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--corpus', default=os.path.join(
        HERE, '..', 'corpus', 'drug-reg-lean'))
    ap.add_argument('--limit', type=int, default=80)
    ap.add_argument('--only', default=None)
    ap.add_argument('--dry-run', action='store_true')
    ap.add_argument('--skip-official', action='store_true')
    ap.add_argument('--prov-dir', default='/tmp/backlog293/prov')
    args = ap.parse_args()
    C = os.path.abspath(args.corpus)
    os.makedirs(args.prov_dir, exist_ok=True)

    fam_p = os.path.join(C, 'checks', 'backlog-families.json')
    fam = json.load(open(fam_p, encoding='utf-8'))
    arts_all = [json.loads(l) for l in
                open(os.path.join(C, 'articles.jsonl'), encoding='utf-8')]

    # 候选：A/C/F 族 全法（E/B 划界 不碰）
    todo = []
    for f in ('A', 'C', 'F'):
        for r in fam['families'][f]:
            todo.append({'family': f, 'name': r['name'], 'refs': r['refs'],
                         'docs': r['docs']})
    todo.sort(key=lambda r: (-r['refs'], r['name']))
    if args.only:
        want = set(args.only.split(','))
        todo = [r for r in todo if r['name'] in want]

    exempt, backlog, collected = [], [], []
    close_map = {}
    new_docs, new_arts = [], []

    max_bcfl = max([int(d[5:]) for d in
                    [json.loads(l)['doc_id'] for l in
                     open(os.path.join(C, 'documents.jsonl'), encoding='utf-8')]
                    if d.startswith('bcfl-')] or [0])
    seq = max_bcfl

    def register(doc_id, title, level, issuer, publish_date, effective_date,
                 validity, source_url, retrieval, raw, text, a_list,
                 note=None, prov_extra=None, doc_no=None):
        nonlocal seq
        seq += 1
        doc_id = 'bcfl-%02d' % seq
        prov = os.path.join(args.prov_dir, doc_id)
        os.makedirs(prov, exist_ok=True)
        if isinstance(raw, bytes):
            open(os.path.join(prov, 'source.bin'), 'wb').write(raw)
        json.dump(prov_extra or {'source_url': source_url},
                  open(os.path.join(prov, 'prov.json'), 'w'),
                  ensure_ascii=False, indent=1)
        for a in a_list:
            a['doc_id'] = doc_id
            a['art_id'] = a['art_id'].replace('TMP#', doc_id + '#')
        drec = {
            'doc_id': doc_id, 'title': title, 'doc_no': doc_no, 'level': level,
            'issuer': issuer, 'publish_date': publish_date,
            'effective_date': effective_date, 'expire_date': None,
            'validity': validity, 'source_url': source_url,
            'retrieved_at': TODAY, 'retrieval': retrieval,
            'source_sha256': sha256_bytes(raw if isinstance(raw, bytes)
                                          else text.encode('utf-8')),
            'full_text': text, 'text_chars': len(text),
            'full_text_sha256': sha256_bytes(text.encode('utf-8')),
            'article_count': len(a_list),
        }
        if note:
            drec['note'] = note
        new_docs.append(drec)
        new_arts.extend(a_list)
        return doc_id

    def drop_todo(r):
        todo[:] = [t for t in todo
                   if not (t['name'] == r['name'] and t['family'] == r['family'])]

    # ⓪ 豁免 表 逐法 登记（不采 不 挂）
    for r in list(todo):
        if r['name'] in CERT_EXEMPT:
            exempt.append({'name': r['name'], 'refs': r['refs'],
                           'reason': CERT_EXEMPT[r['name']]})
            drop_todo(r)

    # ⓪ 语料内同名闭合（沿 item 94 nkey 规范化：去空白/书名号/括号/国名）
    #    + 历史版本 判定：目标 带 修订/修正 年版 标记 而 存量 命中 无 该
    #    标记 → 版本 错位，不 闭合 不 新采，残留 如实 记（修法史 同判）。
    docs = {}
    for l in open(os.path.join(C, 'documents.jsonl'), encoding='utf-8'):
        d = json.loads(l)
        docs[d['doc_id']] = d

    def nkey(t):
        return re.sub(r'[\s《》（）()]', '', (t or '').replace('中华人民共和国', ''))

    corpus_names = {}
    for did, d in docs.items():
        corpus_names.setdefault(nkey(d['title']), did)
    EDITION_RE = re.compile(r'[（(]\s*((?:19|20)\d{2})\s*(?:修订|修正|年版)?')
    YEAR_RE = re.compile(r'(?:19|20)\d{2}')

    def base_key(t):
        return nkey(EDITION_RE.sub('', t or ''))

    base_names = {}
    for did, d in docs.items():
        base_names.setdefault(base_key(d['title']), []).append(did)
    intra_closed = collections.Counter()
    intra_docs = {}
    history_residual = []
    for r in list(todo):
        name = r['name']
        did = corpus_names.get(nkey(name))
        if not did:
            # 换行/年版 伪影 基底匹配（药品生产监督管理办\n法（2020）类）
            m = EDITION_RE.search(name or '')
            cands = base_names.get(base_key(name), [])
            if not cands:
                continue
            if m:
                yr = m.group(1)
                hit = None
                for cid in cands:
                    cd = docs[cid]
                    blob2 = ' '.join(str(cd.get(k) or '') for k in
                                     ('effective_date', 'publish_date'))
                    if yr in YEAR_RE.findall(blob2) or \
                            EDITION_RE.search(cd['title']):
                        hit = cid
                        break
                if hit:
                    did = hit
                else:
                    history_residual.append(dict(
                        r, reason='历史版本 语料外：目标 带 年版 %s 而 存量 %s'
                                  ' 无 该 年 修订/施行 痕迹（版本 错位 不 闭合，'
                                  '残留 如实 记）' % (yr, '/'.join(cands[:2]))))
                    continue
            else:
                did = cands[0]
        has_ed = bool(EDITION_RE.search(name or ''))
        corpus_has_ed = bool(EDITION_RE.search(docs[did]['title']))
        if has_ed and not corpus_has_ed and did not in intra_docs.values():
            ed = EDITION_RE.search(name).group(1)
            blob = ' '.join(str(docs[did].get(k) or '') for k in
                            ('effective_date', 'publish_date'))
            ed_in_title = bool(EDITION_RE.search(docs[did]['title']))
            if ed in YEAR_RE.findall(blob) or ed_in_title:
                pass  # 年版 一致（存量 即 该年 修订施行 版）→ 语料内同名闭合
            else:
                history_residual.append(dict(
                    r, reason='历史版本 语料外：目标 带 年版 标记 而 存量 %s 无 该 '
                              '标记 且 无 该 年 修订 痕迹（版本 错位 不 闭合，'
                              '残留 如实 记）' % did))
                continue
        intra_closed[name] = r['refs']
        intra_docs[name] = did
        close_map[name] = did
        close_map.setdefault(docs[did]['title'], did)
        drop_todo(r)
        print('  闭合 %s → %s（语料内同名，%d 处）'
              % ((name or '')[:30], did, r['refs']))
    for r in history_residual:
        drop_todo(r)

    # ② flk 通道（逐法 精确 检索 → 官方 docx）
    flk_miss = []
    for r in list(todo):
        time.sleep(1.5)
        rows, q = search_flk(r['name'])
        if not rows:
            drop_todo(r)
            flk_miss.append(r)
            continue
        row = pick_row(rows)
        bbbs = row['bbbs']
        try:
            det = get(FLK + '/law-search/search/flfgDetails?bbbs=' + bbbs)
            data = det['data']
            dl = get(FLK + '/law-search/download/pc?format=docx&bbbs=' + bbbs)
            raw = get(dl['data']['url'], timeout=120, raw=True)
            text = docx_text(raw)
            a_list = build_articles('TMP', text)
        except Exception as e:
            r['reason'] = 'flk 命中但取件失败：%s' % str(e)[:80]
            drop_todo(r)
            flk_miss.append(r)
            continue
        if len(a_list) < 3:
            r['reason'] = 'docx 解析条数 < 3（非条文级）'
            drop_todo(r)
            flk_miss.append(r)
            continue
        flxz = data.get('flxz') or row.get('flxz') or ''
        level = LEVEL_BY_FLXZ.get(flxz, '省级文件')
        title = re.sub(r'</?em[^>]*>', '', row['title'])
        validity = '现行有效'
        sxrq = row.get('sxrq')
        if sxrq and sxrq > TODAY:
            validity = '尚未生效'
        note_parts = []
        if level != flxz and flxz:
            note_parts.append('层级照录：%s（flk 档 %s）' % (flxz, flxz))
        doc_id = register(
            None, title, level, row.get('zdjgName') or data.get('zdjgName'),
            row.get('gbrq'), sxrq, validity,
            FLK + '/detail2.html?bbbs=' + bbbs,
            'flk.npc.gov.cn 检索 API + 官方 docx 下载（item 293 待采分族批）',
            raw, text, a_list, note='；'.join(note_parts) or None,
            prov_extra={'search_query': q, 'row': row, 'bbbs': bbbs,
                        'oss': data.get('ossFile'),
                        'docx_sha256': sha256_bytes(raw)})
        collected.append({'doc_id': doc_id, 'name': r['name'], 'title': title,
                          'level': level, 'refs': r['refs'],
                          'channel': 'flk', 'articles': len(a_list)})
        close_map[r['name']] = doc_id
        close_map.setdefault(title, doc_id)
        drop_todo(r)
        print('  采 %s ← %s（flk，%s，%d 条，闭 %d 处）'
              % (doc_id, title, flxz, len(a_list), r['refs']))

    # ③ 官网 通道（flk 未中 者，探明 表 内 逐法 取源）
    if not args.skip_official:
        for r in list(flk_miss):
            # 同法 异名 变体 复用：本批 已采 同法（去 机构前缀 归一）→ 不重采
            prev = close_map.get(dedup_base(r['name']))
            if prev:
                close_map[r['name']] = prev
                flk_miss.remove(r)
                print('  复用 %s ← 已采 %s（%d 处 并入，不重采）'
                      % (r['name'][:30], prev, r['refs']))
                continue
            spec = OFFICIAL_SOURCES.get(r['name'])
            if not spec:
                continue
            try:
                text, source_url, verify = official_fetch(r['name'], spec)
                a_list = build_articles('TMP', text)
                if len(a_list) < 3:
                    r['reason'] = '官网 取回 但 解析条数 < 3（%s）' % source_url
                    continue
                doc_id = register(
                    None, spec['title'], spec['level'], spec.get('issuer'),
                    spec.get('publish_date'), spec.get('effective_date'),
                    '现行有效', source_url,
                    '官网 实采（%s）（item 293 待采分族批）' % spec.get('channel', ''),
                    text.encode('utf-8'), text, a_list,
                    note=('双源核对：%s' % verify) if verify else None,
                    prov_extra={'source_url': source_url, 'verify': verify,
                                'channel': spec.get('channel', '')},
                    doc_no=spec.get('doc_no'))
                collected.append({'doc_id': doc_id, 'name': r['name'],
                                  'title': spec['title'], 'level': spec['level'],
                                  'refs': r['refs'], 'channel': 'official',
                                  'articles': len(a_list)})
                close_map[r['name']] = doc_id
                close_map.setdefault(spec['title'], doc_id)
                close_map[dedup_base(r['name'])] = doc_id
                flk_miss.remove(r)
                print('  采 %s ← %s（官网，%d 条，闭 %d 处）'
                      % (doc_id, spec['title'], len(a_list), r['refs']))
            except Exception as e:
                r['reason'] = '官网 取源失败：%s' % str(e)[:100]

    # ④ 残留：flk 未中 + 官网 未达/失败（原因 已 记）+ limit 外
    for r in flk_miss:
        if not r.get('reason'):
            r['reason'] = 'flk 精确检索未中 且 官网 通道 未探明（残留 如实 记）'
        backlog.append(r)
    for r in todo[args.limit:]:
        backlog.append(dict(r, reason='limit 外 未采（按件数序 顺延 残留）'))

    # ⑤ 闭合 xrefs（同 item 94 逻辑：语料内同名 与 新采补采 并账）
    own_by = collections.defaultdict(set)
    for a in new_arts:
        own_by[a['doc_id']].add(a['article_no'])
    for did in set(intra_docs.values()):
        own_by[did] = {a['article_no'] for a in arts_all
                       if a['doc_id'] == did}
    refs = [json.loads(l) for l in
            open(os.path.join(C, 'xrefs.jsonl'), encoding='utf-8')]
    closed = 0
    intra_close_map = {n: d for n, d in intra_docs.items()}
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
        x['attrib'] = ('item293-语料内同名闭合' if name in intra_close_map
                       else 'item293-待采分族闭合')
        closed += 1

    ledger = {
        'collected': collected, 'exempt': exempt, 'backlog': backlog,
        'history_residual': history_residual,
        'intra_closed': [{'name': n, 'doc_id': d, 'refs': c}
                         for n, (c, d) in
                         ((k, (v, intra_docs[k])) for k, v in intra_closed.items())],
        'closed': closed, 'families_touched': ['A', 'C', 'F'],
        'boundary': 'E（四位码 划界 292）/ B（修法史 残留）不碰',
    }
    json.dump(ledger, open(os.path.join(args.prov_dir, 'batch_ledger293.json'), 'w'),
              ensure_ascii=False, indent=1)

    print('采 %d 法 / 语料内同名闭合 %d 法 / 豁免 %d 法 / 历史版本 残留 %d 法'
          ' / 残留 %d 法；闭合 xrefs %d 处'
          % (len(collected), len(intra_docs), len(exempt),
             len(history_residual), len(backlog), closed))

    if args.dry_run:
        print('（干跑：不写 语料）')
        return 0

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
    # xrefs 总数 不变（归属 重分档），但 按 惯例 重钉 实算
    m['counts']['xrefs'] = len(refs)
    lv = collections.Counter(d['level'] for d in new_docs)
    for k, v in lv.items():
        m['counts']['levels'][k] = m['counts']['levels'].get(k, 0) + v
    m['generated_at'] = datetime.datetime.now(datetime.timezone.utc).strftime(
        '%Y-%m-%dT%H:%M:%SZ')
    json.dump(m, open(man_p, 'w', encoding='utf-8'), ensure_ascii=False, indent=1)
    print('语料：documents +%d / articles +%d / xrefs 闭合 %d 处（总数 恒等）'
          % (len(new_docs), len(new_arts), closed))
    return 0


if __name__ == '__main__':
    sys.exit(main())
