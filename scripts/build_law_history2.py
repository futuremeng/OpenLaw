#!/usr/bin/env python3
"""build_law_history2.py — 修法史第二批补圈 + 部门规章修改决定（item 144）。

续 item 112（build_law_history.py）的版次链底座：
  1) 两法一条例待圈版本补圈：
     药品管理法 1984 制定 / 2001 修订 / 2013 第一次修正 本文
     + 2013/2015 修改决定独立文本；
     实施条例 2002 制定 / 2016 第一次修订 本文 + 2016/2019 修改决定；
  2) 部门规章修改决定能圈尽圈：
     总局令第37号（修改部分规章，2017）、卫生部海关总署令第86号
     （药品进口管理办法，2012）、总局令第28号（GSP，2016）三份决定，
     以及 37 号令所修五部办法的 2017 修正本合文本 + 药品进口/经营许可证
     办法 制定本 + GSP 2013 制定本；
  3) 六件在档部门规章文档挂版次记录字段（现行/修正本），版次链闭合；
  4) manifest history 节扩样（新法族入链），formalisation history 源逐件钉死。

取源：gov.cn 国务院公报（官方）+ npc.gov.cn（官方）+ NMPA 官网（官方）；
1984 本文取 lawdb 镜像（非官方，npc 2019 题注核对通过/公布日）；
2013 修正本取百度百科转写（经 BrowserOS neo 取页，2001 公报本 + 2013
决定第二条核对）。缺口如实挂账，见 CORRECTIONS.md C-016~C-020。

用法：python3 scripts/build_law_history2.py [--corpus ...] [--dry-run]
退出码 0 = 入库完成。新批次接入 = 在 NEW_DOCS 里加一行。
"""
import json
import os
import re
import sys
import hashlib
import argparse
import collections

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from build_law_history import (build_articles, extract_xrefs,  # noqa: E402
                               sha256_bytes)
import datetime  # noqa: E402

HERE = os.path.dirname(os.path.abspath(__file__))
REPO = os.path.abspath(os.path.join(HERE, '..'))
SRC = '/tmp/srcs'
TMP = '/tmp'

RETRIEVED = '2026-12-15'


# ---------------------------------------------------------------- 清洗
def clean_html(h, encoding='utf-8'):
    if isinstance(h, bytes):
        h = h.decode(encoding, errors='replace')
    t = re.sub(r'<script.*?</script>', '', h, flags=re.S)
    t = re.sub(r'<style.*?</style>', '', t, flags=re.S)
    t = re.sub(r'<[^>]+>', '', t)
    for a, b in (('nbsp', ' '), ('gt', '>'), ('lt', '<'), ('amp', '&'),
                 ('ldquo', '“'), ('rdquo', '”'), ('mdash', '—'),
                 ('ensp', ' '), ('emsp', ' ')):
        t = t.replace('&%s;' % a, b)
    t = re.sub(r'[ \t\ufeff]+', ' ', t)
    t = re.sub(r'\n\s*\n+', '\n', t)
    return t.strip()


def read_src(path, encoding='utf-8'):
    return clean_html(open(path, 'rb').read(), encoding=encoding)


def sha256_file(path):
    return hashlib.sha256(open(path, 'rb').read()).hexdigest()


def sha256_str(s):
    return hashlib.sha256(s.encode('utf-8')).hexdigest()


# ---------------------------------------------------------------- 文本切分
def slice_decision(t, end_marker='本决定自公布之日起施行'):
    """决定文本 = 从令号起至 施行自述句 止（含）。"""
    i = t.find(end_marker)
    if i < 0:
        raise ValueError('决定施行自述未找到: %r' % end_marker)
    return t[:i + len(end_marker)].strip()


def slice_measure(t, title, next_titles, after=0):
    """办法修正本合文本 = 办法标题起至下一办法标题止（after = 决定结束位置）。"""
    i = t.find(title, after)
    if i < 0:
        raise ValueError('办法标题未找到: %s' % title)
    ends = [t.find(nt, i + len(title)) for nt in next_titles]
    ends = [e for e in ends if e > 0]
    j = min(ends) if ends else len(t)
    return t[i:j].strip()


def uncramp(text):
    """公报页把多部办法挤在同一行时分条换行（split_articles 按行匹配）。

    两步：
    1) 章题与条题粘连（「第十一章　附　则第五十七条」）先断开；
    2) 条标记前是空白（全角/半角空格、制表）时切分——正文交叉引用
    （「本法第五十二条」）前无空白，不会被误切。
    """
    out = []
    head_glue = re.compile(
        r'(第[一二三四五六七八九十百零千]+章[^\n第]{0,12})'
        r'(第[一二三四五六七八九十百零千]+条)')
    for ln in text.split('\n'):
        ln = head_glue.sub(r'\1\n\2', ln)
        for ln2 in ln.split('\n'):
            marks = re.findall(r'第[一二三四五六七八九十百零千]+条', ln2)
            if len(marks) >= 3:
                parts = re.split(
                    r'(?<=[\u3000 \t])(?=第[一二三四五六七八九十百零千]+条)', ln2)
                out.extend(p.strip() for p in parts if p.strip())
            else:
                out.append(ln2)
    return '\n'.join(out)


# ---------------------------------------------------------------- 新文档清单
# 每项：doc_id/title/doc_no/issuer/level/publish/effective/expire/validity/
#       source_url/source_sha/source_file/retrieval/stage/version_of/version_no/
#       amendment(可选)/amends(可选)/whole(可选，决定类全文单条)/text(清洗后文本)
GZ37 = 'http://www.gov.cn/gongbao/content/2018/content_5268789.htm'
GZ37_LOCAL = os.path.join(SRC, 'gz37.txt')
JINKOU = 'http://www.gov.cn/gongbao/content/2004/content_2283042.htm'
GSPJD = 'http://www.gov.cn/gongbao/content/2017/content_5174528.htm'
NMPA37 = ('https://www.nmpa.gov.cn/directory/web/nmpa/xxgk/fgwj/nbmgzh/'
          '20171121164901870.html')

MEASURE37_NEXT = [
    '互联网药品信息服务管理办法', '药品生产监督管理办法',
    '医疗器械生产监督管理办法', '医疗器械经营监督管理办法',
    '蛋白同化制剂和肽类激素进出口管理办法', '食品生产许可管理办法',
    '食品经营许可管理办法',
]


def build_new_docs():
    docs = []

    def add(**kw):
        docs.append(kw)

    # ---- 药品管理法 1984 制定本（lawdb 镜像，非官方；npc 2019 题注核对）
    t1984 = read_src(os.path.join(TMP, 'law1984.html'), encoding='gbk')
    add(doc_id='ypfl-1984', title='中华人民共和国药品管理法',
        doc_no='主席令第十八号', issuer='全国人民代表大会常务委员会',
        level='法律', publish_date='1984-09-20', effective_date='1985-07-01',
        expire_date='2001-12-01', validity='已修订（2001-12-01 修订版施行）',
        source_url='http://lawdb.cncourt.org/show.php?fid=3760',
        source_sha=sha256_file(os.path.join(TMP, 'law1984.html')),
        source_file='law1984.html',
        retrieval='lawdb 镜像（非官方源）；主席令第18号、1984-09-20 公布/'
                  '1985-07-01 施行经 npc.gov.cn 2019 本文题注核对',
        stage='制定', version_of='中华人民共和国药品管理法',
        version_no='1984-09-20', text=t1984)

    # ---- 药品管理法 2001 修订本（gov.cn 2001 公报）
    add(doc_id='ypfl-2001', title='中华人民共和国药品管理法',
        doc_no='主席令第四十五号', issuer='全国人民代表大会常务委员会',
        level='法律', publish_date='2001-02-28', effective_date='2001-12-01',
        expire_date='2013-12-28', validity='已修正（2013-12-28 第一次修正）',
        source_url='http://www.gov.cn/gongbao/content/2001/content_60707.htm',
        source_sha=sha256_file(os.path.join(SRC, 'law2001.txt')),
        source_file='srcs/law2001.txt',
        retrieval='gov.cn 国务院公报 2001 年第 13 号（官方）',
        stage='修订（第一次）', version_of='中华人民共和国药品管理法',
        version_no='2001-02-28',
        text=read_src(os.path.join(SRC, 'law2001.txt')))

    # ---- 药品管理法 2013 第一次修正本（百度百科转写，经 neo 取页）
    t2013 = open(os.path.join(TMP, 'ypfl2013_baike.txt'), encoding='utf-8').read()
    j = t2013.find('词条图册')
    if j > 0:
        t2013 = t2013[:j]
    t2013 = t2013.replace('[1]', '').strip()
    add(doc_id='ypfl-2013', title='中华人民共和国药品管理法',
        doc_no='主席令第八号（2013-12-28 公布）',
        issuer='全国人民代表大会常务委员会', level='法律',
        publish_date='2013-12-28', effective_date='2013-12-28',
        expire_date='2015-04-24', validity='已修正（2015-04-24 第二次修正）',
        source_url=('https://baike.baidu.com/item/'
                    '%E4%B8%AD%E5%8D%8E%E4%BA%BA%E6%B0%91%E5%85%B1%E5%92%8C'
                    '%E5%9B%BD%E8%8D%AF%E5%93%81%E7%AE%A1%E7%90%86%E6%B3%95'
                    '%EF%BC%882013%E4%BF%AE%E6%AD%A3%EF%BC%89/22385507'),
        source_sha=sha256_str(t2013), source_file='ypfl2013_baike.txt',
        retrieval='百度百科 2013 修正本转写（BrowserOS neo 取页）；'
                  '与 2001 公报本 + 2013 决定第二条（第十三条）核对',
        stage='第一次修正', version_of='中华人民共和国药品管理法',
        version_no='2013-12-28',
        amendment={'seq': '第一次修正',
                   'name': '《关于修改〈中华人民共和国海洋环境保护法〉等'
                           '七部法律的决定》',
                   'adopted': '2013-12-28', 'effective': '2013-12-28',
                   'source_doc': 'ypfl-dec-2013',
                   'basis': '决定第二条 对药品管理法作出修改（第十三条）'},
        text=t2013)

    # ---- 2013 修改决定（npc.gov.cn）
    add(doc_id='ypfl-dec-2013',
        title='全国人民代表大会常务委员会关于修改《中华人民共和国海洋'
              '环境保护法》等七部法律的决定',
        doc_no='主席令第八号', issuer='全国人民代表大会常务委员会',
        level='法律', publish_date='2013-12-28', effective_date='2013-12-28',
        expire_date=None, validity='现行有效（部分被 2015/2019 修正吸收）',
        source_url='http://www.npc.gov.cn/zgrdw/npc/lfzt/rlyw/2016-08/26/'
                   'content_1995809.htm',
        source_sha=sha256_file(os.path.join(TMP, 'npc_dec2013.html')),
        source_file='npc_dec2013.html',
        retrieval='npc.gov.cn 法律专区（官方）；修正案来源文，全文单条',
        stage='第一次修正依据', version_of='全国人民代表大会常务委员会关于'
                   '修改《中华人民共和国海洋环境保护法》等七部法律的决定'
                   '（2013）', version_no='2013-12-28', whole=True,
        amends=['中华人民共和国药品管理法'],
        text=read_src(os.path.join(TMP, 'npc_dec2013.html')))

    # ---- 2015 修改决定（npc.gov.cn）
    add(doc_id='ypfl-dec-2015',
        title='全国人民代表大会常务委员会关于修改《中华人民共和国药品'
              '管理法》的决定',
        doc_no='主席令第二十一号', issuer='全国人民代表大会常务委员会',
        level='法律', publish_date='2015-04-24', effective_date='2015-04-24',
        expire_date=None, validity='现行有效（部分被 2019 修订吸收）',
        source_url='http://www.npc.gov.cn/npc/c1773/c1848/c21114/c35494/'
                   'c35497/201905/t20190521_261810.html',
        source_sha=sha256_file(os.path.join(TMP, 'npc_dec2015.html')),
        source_file='npc_dec2015.html',
        retrieval='npc.gov.cn 法律专题（官方）；修正案来源文，全文单条',
        stage='第二次修正依据',
        version_of='全国人民代表大会常务委员会关于修改《中华人民共和国'
                   '药品管理法》的决定（2015）', version_no='2015-04-24',
        whole=True, amends=['中华人民共和国药品管理法'],
        text=read_src(os.path.join(TMP, 'npc_dec2015.html')))

    # ---- 实施条例 2002 制定本（gov.cn 2002 公报）
    add(doc_id='ypstl-2002-1', title='中华人民共和国药品管理法实施条例',
        doc_no='国务院令第360号', issuer='国务院', level='行政法规',
        publish_date='2002-08-04', effective_date='2002-09-15',
        expire_date='2016-02-06', validity='已修订（2016-02-06 第一次修订）',
        source_url='http://www.gov.cn/gongbao/content/2002/content_61719.htm',
        source_sha=sha256_file(os.path.join(SRC, 'stl2002.txt')),
        source_file='srcs/stl2002.txt',
        retrieval='gov.cn 国务院公报 2002 年第 27 号（官方）',
        stage='制定', version_of='中华人民共和国药品管理法实施条例',
        version_no='2002-08-04',
        text=read_src(os.path.join(SRC, 'stl2002.txt')))

    # ---- 实施条例 2016 第一次修订本（gov.cn 2016 公报增刊）
    add(doc_id='ypstl-2016', title='中华人民共和国药品管理法实施条例',
        doc_no='国务院令第666号（2016-02-06 公布）', issuer='国务院',
        level='行政法规', publish_date='2016-02-06', effective_date='2016-02-06',
        expire_date='2019-03-02', validity='已修改（2019-03-02 第二次修改）',
        source_url='http://www.gov.cn/gongbao/content/2016/content_5139391.htm',
        source_sha=sha256_file(os.path.join(SRC, 'stl2016.txt')),
        source_file='srcs/stl2016.txt',
        retrieval='gov.cn 国务院公报 2016 年增刊（官方）',
        stage='第一次修订', version_of='中华人民共和国药品管理法实施条例',
        version_no='2016-02-06',
        amendment={'seq': '第一次修订',
                   'name': '《国务院关于修改部分行政法规的决定》',
                   'adopted': '2016-02-06', 'effective': '2016-02-06',
                   'source_doc': 'ypstl-dec-2016',
                   'basis': '666 号令决定附件 对药品管理法实施条例作出修改'},
        text=read_src(os.path.join(SRC, 'stl2016.txt')))

    # ---- 2016 修改决定（666 号）
    add(doc_id='ypstl-dec-2016', title='国务院关于修改部分行政法规的决定',
        doc_no='国务院令第666号', issuer='国务院', level='行政法规',
        publish_date='2016-02-06', effective_date='2016-02-06',
        expire_date=None, validity='现行有效（部分被 2019/2024 决定吸收）',
        source_url='http://www.gov.cn/gongbao/content/2016/content_5054714.htm',
        source_sha=sha256_file(os.path.join(SRC, 'dec666.txt')),
        source_file='srcs/dec666.txt',
        retrieval='gov.cn 国务院公报 2016 年第 6 号（官方）；'
                  '修正案来源文，全文单条',
        stage='第一次修订依据', version_of='国务院关于修改部分行政法规的'
                   '决定（2016）', version_no='2016-02-06', whole=True,
        amends=['中华人民共和国药品管理法实施条例'],
        text=read_src(os.path.join(SRC, 'dec666.txt')))

    # ---- 2019 修改决定（709 号）
    add(doc_id='ypstl-dec-2019', title='国务院关于修改部分行政法规的决定',
        doc_no='国务院令第709号', issuer='国务院', level='行政法规',
        publish_date='2019-03-02', effective_date='2019-03-02',
        expire_date=None, validity='现行有效（部分被 2024 决定吸收）',
        source_url='http://www.gov.cn/gongbao/content/2019/content_5377104.htm',
        source_sha=sha256_file(os.path.join(SRC, 'dec709.txt')),
        source_file='srcs/dec709.txt',
        retrieval='gov.cn 国务院公报 2019 年第 9 号（官方）；'
                  '修正案来源文，全文单条',
        stage='第二次修改依据', version_of='国务院关于修改部分行政法规的'
                   '决定（2019）', version_no='2019-03-02', whole=True,
        amends=['中华人民共和国药品管理法实施条例'],
        text=read_src(os.path.join(SRC, 'dec709.txt')))

    # ---- 部门规章：37 号令决定 + 五办法 2017 修正本
    g37 = read_src(GZ37_LOCAL)
    dec37 = slice_decision(g37)
    g37_dec_end = g37.find('本决定自公布之日起施行') + len('本决定自公布之日起施行')
    add(doc_id='gzjd-2017',
        title='国家食品药品监督管理总局关于修改部分规章的决定',
        doc_no='国家食品药品监督管理总局令第37号',
        issuer='国家食品药品监督管理总局', level='部门规章',
        publish_date='2017-11-17', effective_date='2017-11-17',
        expire_date=None, validity='现行有效',
        source_url=NMPA37,
        source_sha=sha256_file(os.path.join(SRC, 'nmpa37.txt')),
        source_file='srcs/nmpa37.txt',
        retrieval='NMPA 官网 法规文件库（官方； gov.cn 2018 公报 5268789 '
                  '同文核对）；修正案来源文，全文单条',
        stage='修改部分规章依据', version_of='国家食品药品监督管理总局关于'
                   '修改部分规章的决定（2017）', version_no='2017-11-17',
        whole=True,
        amends=['药品经营许可证管理办法', '互联网药品信息服务管理办法',
                '药品生产监督管理办法', '医疗器械生产监督管理办法',
                '医疗器械经营监督管理办法',
                '蛋白同化制剂和肽类激素进出口管理办法', '食品生产许可管理办法',
                '食品经营许可管理办法'],
        text=dec37)

    measures37 = [
        ('ypjyxk-2017', '药品经营许可证管理办法', '2004-02-04',
         '国家食品药品监督管理总局令第37号（2017-11-17 公布）',
         '2017-11-17', '2024-01-01',
         '已废止（2024-01-01 药品经营和使用质量监督管理办法施行，'
         '总局令第84号附则废止）',
         '修正', 'ypjyxk-2004'),
        ('hlwy-2017', '互联网药品信息服务管理办法', '2004-07-08',
         '国家食品药品监督管理总局令第37号（2017-11-17 公布）',
         '2017-11-17', '2021-06-30', '已修改（2021-06-30 修正，现行版见 '
         'gz-420eaf67b1ae）', '修正', 'hlwy-2004'),
        ('ypsc-2017', '药品生产监督管理办法', '2004-08-05',
         '国家食品药品监督管理总局令第37号（2017-11-17 公布）',
         '2017-11-17', '2020-07-01', '已修订（2020-07-01 修订版施行，'
         '现行版见 gz-1528e392f540）', '修正', 'ypsc-2004'),
        ('ylqxsc-2017', '医疗器械生产监督管理办法', '2014-07-30',
         '国家食品药品监督管理总局令第37号（2017-11-17 公布）',
         '2017-11-17', '2022-05-01', '已修订（2022-05-01 修订版施行，'
         '现行版见 gz-05faaaa77ab2）', '修正', 'ylqxsc-2014'),
        ('ylqxjy-2017', '医疗器械经营监督管理办法', '2014-07-30',
         '国家食品药品监督管理总局令第37号（2017-11-17 公布）',
         '2017-11-17', '2022-05-01', '已修订（2022-05-01 修订版施行，'
         '现行版见 gz-0a75859763e7）', '修正', 'ylqxjy-2014'),
    ]
    issuers = {
        'ypjyxk-2017': '国家食品药品监督管理总局',
        'hlwy-2017': '国家食品药品监督管理总局',
        'ypsc-2017': '国家食品药品监督管理总局',
        'ylqxsc-2017': '国家食品药品监督管理总局',
        'ylqxjy-2017': '国家食品药品监督管理总局',
    }
    # 各办法修正本在 5268789 页面上的起始位置（决定后按标题切分）
    for did, title, prev_pub, doc_no, eff, exp, validity, stage, prev in measures37:
        nxt = [t for t in MEASURE37_NEXT if t != title]
        sec = slice_measure(g37, title, nxt, after=g37_dec_end)
        add(doc_id=did, title=title, doc_no=doc_no,
            issuer=issuers[did], level='部门规章',
            publish_date=eff, effective_date=eff, expire_date=exp,
            validity=validity, source_url=GZ37,
            source_sha=sha256_file(GZ37_LOCAL), source_file='srcs/gz37.txt',
            retrieval='gov.cn 国务院公报 2018 年第 6 号 37 号令合文本 '
                      '（官方）；%s 修正本' % title,
            stage=stage, version_of=title, version_no=eff,
            amendment={'seq': stage, 'name': '《国家食品药品监督管理总局'
                       '关于修改部分规章的决定》', 'adopted': '2017-11-17',
                       'effective': '2017-11-17', 'source_doc': 'gzjd-2017',
                       'basis': '37 号令决定对该办法部分条款予以修改'},
            text=sec)

    # ---- 办法制定本（37 号令所修五办法的旧版 + 进口办法 2003 + GSP 2013）
    orig = [
        ('ypjyxk-2004', '药品经营许可证管理办法',
         '国家食品药品监督管理局令第6号', '国家食品药品监督管理局',
         '2004-02-04', '2004-02-04', '2017-11-17',
         '已修正（2017-11-17 第一次修正）',
         'http://www.gov.cn/gongbao/content/2004/content_62941.htm',
         'ypjyxk2004.txt', 'gov.cn 国务院公报 2004 年第 8 号（官方）', '制定'),
        ('hlwy-2004', '互联网药品信息服务管理办法',
         '国家食品药品监督管理局令第9号', '国家食品药品监督管理局',
         '2004-07-08', '2004-07-08', '2017-11-17',
         '已修正（2017-11-17 第一次修正）',
         'http://www.gov.cn/gongbao/content/2005/content_63240.htm',
         'hlwy2004.txt', 'gov.cn 国务院公报 2005 年第 4 号（官方）', '制定'),
        ('ypsc-2004', '药品生产监督管理办法',
         '国家食品药品监督管理局令第14号', '国家食品药品监督管理局',
         '2004-08-05', '2004-08-05', '2017-11-17',
         '已修正（2017-11-17 第一次修正）',
         'http://www.gov.cn/gongbao/content/2005/content_64201.htm',
         'ypsc2004.txt', 'gov.cn 国务院公报 2005 年第 6 号（官方）', '制定'),
        ('ylqxsc-2014', '医疗器械生产监督管理办法',
         '国家食品药品监督管理总局令第7号', '国家食品药品监督管理总局',
         '2014-07-30', '2014-10-01', '2017-11-17',
         '已修正（2017-11-17 第一次修正）',
         'http://www.gov.cn/gongbao/content/2014/content_2765483.htm',
         'ylqxsc2014.txt', 'gov.cn 国务院公报 2014 年第 20 号（官方）', '制定'),
        ('ylqxjy-2014', '医疗器械经营监督管理办法',
         '国家食品药品监督管理总局令第8号', '国家食品药品监督管理总局',
         '2014-07-30', '2014-10-01', '2017-11-17',
         '已修正（2017-11-17 第一次修正）',
         'http://www.gov.cn/gongbao/content/2014/content_2771083.htm',
         'ylqxjy2014.txt', 'gov.cn 国务院公报 2014 年第 20 号（官方）', '制定'),
        ('ypjg-2003', '药品进口管理办法',
         '国家食品药品监督管理局 海关总署令第4号',
         '国家食品药品监督管理局、海关总署',
         '2003-08-18', '2004-01-01', '2012-08-24',
         '已修正（2012-08-24 第一次修正）',
         'http://www.gov.cn/gongbao/content/2004/content_63149.htm',
         'ypjg2003.txt', 'gov.cn 国务院公报 2004 年第 4 号（官方）', '制定'),
        ('ypgsp-2013', '药品经营质量管理规范', '卫生部令第90号', '卫生部',
         '2012-10-11', '2013-06-01', '2016-07-13',
         '已修正（2016-07-13 第一次修正）',
         'http://www.gov.cn/gongbao/content/2013/content_2390162.htm',
         'gsp2013.txt', 'gov.cn 国务院公报 2013 年第 10 号（官方）', '制定'),
    ]
    for did, title, doc_no, issuer, pub, eff, exp, validity, url, fn, ret, stage in orig:
        add(doc_id=did, title=title, doc_no=doc_no, issuer=issuer,
            level='部门规章', publish_date=pub, effective_date=eff,
            expire_date=exp, validity=validity, source_url=url,
            source_sha=sha256_file(os.path.join(SRC, fn)),
            source_file='srcs/' + fn, retrieval=ret, stage=stage,
            version_of=title, version_no=pub,
            text=read_src(os.path.join(SRC, fn)))

    # ---- 86 号令决定（药品进口管理办法 2012 修正）
    t86 = read_src(os.path.join(SRC, 'jinkou2012.txt'))
    # 决定文本 = 至「重新公布。」句（86 号令决定施行自述后附重公布句）
    k = t86.find('重新公布。')
    if k < 0:
        raise ValueError('86 号令决定重公布句未找到')
    dec86 = t86[:k + len('重新公布。')].strip()
    add(doc_id='ypjgjd-2012',
        title='卫生部 海关总署关于修改《药品进口管理办法》的决定',
        doc_no='卫生部 海关总署令第86号',
        issuer='卫生部、海关总署', level='部门规章',
        publish_date='2012-08-24', effective_date='2012-08-24',
        expire_date=None, validity='现行有效',
        source_url=JINKOU,
        source_sha=sha256_file(os.path.join(SRC, 'jinkou2012.txt')),
        source_file='srcs/jinkou2012.txt',
        retrieval='gov.cn 国务院公报 2012 年第 34 号（官方）；'
                  '修正案来源文，全文单条',
        stage='第一次修正依据', version_of='卫生部 海关总署关于修改'
                   '《药品进口管理办法》的决定（2012）', version_no='2012-08-24',
        whole=True, amends=['药品进口管理办法'], text=dec86)

    # ---- 28 号令决定（GSP 2016 修正）
    tg = read_src(os.path.join(SRC, 'gsp2016.txt'))
    k = tg.find('本决定自公布之日起施行')
    dec28 = tg[:k + len('本决定自公布之日起施行')].strip() if k > 0 else tg
    add(doc_id='ypgspjd-2016',
        title='国家食品药品监督管理总局关于修改《药品经营质量管理规范》的决定',
        doc_no='国家食品药品监督管理总局令第28号',
        issuer='国家食品药品监督管理总局', level='部门规章',
        publish_date='2016-07-13', effective_date='2016-07-13',
        expire_date=None, validity='现行有效',
        source_url=GSPJD,
        source_sha=sha256_file(os.path.join(SRC, 'gsp2016.txt')),
        source_file='srcs/gsp2016.txt',
        retrieval='gov.cn 国务院公报 2017 年第 7 号（官方）；'
                  '修正案来源文，全文单条',
        stage='第一次修正依据', version_of='国家食品药品监督管理总局关于'
                   '修改《药品经营质量管理规范》的决定（2016）',
        version_no='2016-07-13', whole=True,
        amends=['药品经营质量管理规范'], text=dec28)

    return docs


# ---------------------------------------------------------------- 在档文档挂版次
# 六件在档部门规章 = 相应法族的现行/修正版本记录（版次链闭合）。
MARK_EXISTING = {
    'gz-420eaf67b1ae': {
        'version_of': '互联网药品信息服务管理办法',
        'version_no': '2021-06-30', 'version_kind': 'history',
        'version_stage': '修正（现行）',
        'note': '2021-06-30 修正决定来源未钉（doc_no 令第26号 待复核），'
                '挂账 C-018',
    },
    'gz-b1e4e863c4d3': {
        'version_of': '药品进口管理办法',
        'version_no': '2012-08-24', 'version_kind': 'history',
        'version_stage': '修正（现行）',
        'amendment': {'seq': '第一次修正',
                      'name': '《卫生部 海关总署关于修改〈药品进口管理'
                              '办法〉的决定》',
                      'adopted': '2012-08-24', 'effective': '2012-08-24',
                      'source_doc': 'ypjgjd-2012',
                      'basis': '86 号令决定 第十七条第十四项/第二十五条'
                               '第一款第五项'},
        'effective_override': '2012-08-24',
    },
    'gz-d612e0c0726f': {
        'version_of': '药品经营质量管理规范',
        'version_no': '2016-07-13', 'version_kind': 'history',
        'version_stage': '修正（现行）',
        'amendment': {'seq': '第一次修正',
                      'name': '《国家食品药品监督管理总局关于修改〈药品'
                              '经营质量管理规范〉的决定》',
                      'adopted': '2016-07-13', 'effective': '2016-07-13',
                      'source_doc': 'ypgspjd-2016',
                      'basis': '28 号令决定 自公布之日起施行'},
        'effective_override': '2016-07-13',
    },
    'gz-1528e392f540': {
        'version_of': '药品生产监督管理办法',
        'version_no': '2020-01-03', 'version_kind': 'history',
        'version_stage': '修订（现行）',
    },
    'gz-05faaaa77ab2': {
        'version_of': '医疗器械生产监督管理办法',
        'version_no': '2022-03-10', 'version_kind': 'history',
        'version_stage': '修订（现行）',
    },
    'gz-0a75859763e7': {
        'version_of': '医疗器械经营监督管理办法',
        'version_no': '2022-03-10', 'version_kind': 'history',
        'version_stage': '修订（现行）',
    },
}


# ---------------------------------------------------------------- main
def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--corpus', default=os.path.join(REPO, 'corpus',
                                                     'drug-reg-lean'))
    ap.add_argument('--dry-run', action='store_true')
    args = ap.parse_args()
    C = os.path.abspath(args.corpus)

    docs = [json.loads(l) for l in
            open(os.path.join(C, 'documents.jsonl'), encoding='utf-8')]
    arts = [json.loads(l) for l in
            open(os.path.join(C, 'articles.jsonl'), encoding='utf-8')]
    xr = [json.loads(l) for l in
          open(os.path.join(C, 'xrefs.jsonl'), encoding='utf-8')]
    by_id = {d['doc_id']: d for d in docs}

    new_docs = build_new_docs()
    new_ids = {d['doc_id'] for d in new_docs}
    assert not (new_ids & set(by_id)), '新 doc_id 与在档冲突: %s' % (
        new_ids & set(by_id))

    # 在档六件挂版次字段
    marked = 0
    for did, mk in MARK_EXISTING.items():
        d = by_id.get(did)
        if not d:
            print('WARN 在档标记目标缺位: %s' % did)
            continue
        for f in ('version_of', 'version_no', 'version_kind', 'version_stage'):
            d[f] = mk[f]
        if mk.get('amendment'):
            d['amendment'] = mk['amendment']
        if mk.get('effective_override'):
            d['effective_date'] = mk['effective_override']
        if mk.get('note'):
            d['version_note'] = mk['note']
        marked += 1

    # 新文档 → documents 记录 + articles
    new_arts = []
    n_total = 0
    for nd in new_docs:
        text = nd['text']
        rec = {
            'doc_id': nd['doc_id'], 'title': nd['title'],
            'doc_no': nd['doc_no'], 'level': nd['level'],
            'issuer': nd['issuer'], 'publish_date': nd['publish_date'],
            'effective_date': nd['effective_date'],
            'expire_date': nd['expire_date'], 'validity': nd['validity'],
            'source_url': nd['source_url'], 'retrieved_at': RETRIEVED,
            'retrieval': nd['retrieval'], 'source_sha256': nd['source_sha'],
            'source_file': nd['source_file'], 'openlaw_law_id': None,
            'full_text_sha256': sha256_str(text),
            'full_text': text,
            'text_chars': len(text),
            'version_of': nd['version_of'], 'version_no': nd['version_no'],
            'version_kind': 'history', 'version_stage': nd['stage'],
        }
        if nd.get('amendment'):
            rec['amendment'] = nd['amendment']
        if nd.get('whole'):
            rec['structure'] = 'whole'
            rec['note'] = 'whole——决定类全文单条通道（同 ypsd-2024 先例）'
            arts_row = [{'art_id': '%s#A001' % nd['doc_id'],
                         'doc_id': nd['doc_id'], 'article_no': '全文',
                         'art_index': None, 'order': 1,
                         'paragraphs': [{'p_index': 1, 'text': text}],
                         'text': text,
                         'note': 'whole——决定类全文单条通道'}]
            rec['article_count'] = 1
        else:
            built = build_articles(nd['doc_id'], uncramp(text))
            rec['article_count'] = len(built)
            arts_row = built
        if nd.get('amends'):
            rec['amends'] = nd['amends']
        docs.append(rec)
        new_arts.extend(arts_row)
        n_total += 1
        print('OK 新文档 %s（%s，%d 条）' % (
            nd['doc_id'], nd['stage'], rec['article_count']))

    # xrefs：新文档条文抽取（与 build_law_history 同族口径）
    import build_law_history as blh
    blh.ALL_ART_INDEX = {}
    for a in arts:
        blh.ALL_ART_INDEX[(a['doc_id'], a.get('article_no'))] = True
    all_docs = docs
    new_xr = extract_xrefs(new_arts, all_docs)
    for a in new_arts:
        blh.ALL_ART_INDEX[(a['doc_id'], a.get('article_no'))] = True
    print('xrefs 新增 %d 条（新文档）' % len(new_xr))

    # 版次链恒等自检
    fams = collections.defaultdict(list)
    for d in docs:
        if d.get('version_of'):
            fams[d['version_of']].append(d)
    for fam, ms in fams.items():
        ms = sorted(ms, key=lambda x: x['effective_date'])
        for a, b in zip(ms, ms[1:]):
            if a.get('expire_date') != b['effective_date']:
                print('ERR 版次链 %s: %s expire %s != %s effective %s' % (
                    fam, a['doc_id'], a.get('expire_date'),
                    b['doc_id'], b['effective_date']))

    if args.dry_run:
        print('DRY-RUN：新文档 %d 件 / 条文 %d 条 / xrefs %d 条 / 标记 %d 件'
              % (n_total, len(new_arts), len(new_xr), marked))
        return

    # ---- 落盘
    with open(os.path.join(C, 'documents.jsonl'), 'w', encoding='utf-8') as f:
        for d in docs:
            f.write(json.dumps(d, ensure_ascii=False) + '\n')
    with open(os.path.join(C, 'articles.jsonl'), 'w', encoding='utf-8') as f:
        for a in arts + new_arts:
            f.write(json.dumps(a, ensure_ascii=False) + '\n')
    with open(os.path.join(C, 'xrefs.jsonl'), 'w', encoding='utf-8') as f:
        for r in xr + new_xr:
            f.write(json.dumps(r, ensure_ascii=False) + '\n')

    # ---- manifest history 节扩样
    man = json.load(open(os.path.join(C, 'manifest.json'), encoding='utf-8'))
    hist = man['history']
    hist['as_of'] = RETRIEVED
    hist['item'] = 144
    hist['method'] = ('lexifina/global-law 版次链本地化：每修法一版本记录，'
                      'doc_id+version_no+生效日+修正案来源，provenance '
                      'sha256 钉死；第二批（item 144）补圈两法一条例待圈版本'
                      '与部门规章修改决定')
    for s in ('gzjd-2017', 'ypjgjd-2012', 'ypgspjd-2016',
              'ypfl-dec-2013', 'ypfl-dec-2015', 'ypstl-dec-2016',
              'ypstl-dec-2019'):
        if s not in hist['amendment_sources']:
            hist['amendment_sources'].append(s)

    fams_new = {
        '中华人民共和国药品管理法': {
            'versions': [
                {'doc_id': 'ypfl-1984', 'version_no': '1984-09-20',
                 'effective_date': '1985-07-01', 'expire_date': '2001-12-01',
                 'stage': '制定', 'in_corpus': 'new'},
                {'doc_id': 'ypfl-2001', 'version_no': '2001-02-28',
                 'effective_date': '2001-12-01', 'expire_date': '2013-12-28',
                 'stage': '修订（第一次）', 'in_corpus': 'new'},
                {'doc_id': 'ypfl-2013', 'version_no': '2013-12-28',
                 'effective_date': '2013-12-28', 'expire_date': '2015-04-24',
                 'stage': '第一次修正', 'in_corpus': 'new'},
                {'doc_id': 'ypfl-2015', 'version_no': '2015-04-24',
                 'effective_date': '2015-04-24', 'expire_date': '2019-12-01',
                 'stage': '第二次修正', 'in_corpus': 'existing'},
                {'doc_id': 'ypfl-2019', 'version_no': '2019-08-26',
                 'effective_date': '2019-12-01', 'expire_date': None,
                 'stage': '修订（现行）', 'in_corpus': 'existing'},
            ],
            'gaps': [
                '1984 制定本官方源（1985 年国务院公报）未检得，取 lawdb '
                '镜像替代（主席令第18号、通过/公布日经 npc 2019 题注核对）',
                '2013 第一次修正本官方全文未检得（flk/npc/gov.cn 均无），'
                '取百度百科转写（经 2001 公报本 + 2013 决定第二条核对）',
            ],
        },
        '中华人民共和国药品管理法实施条例': {
            'versions': [
                {'doc_id': 'ypstl-2002-1', 'version_no': '2002-08-04',
                 'effective_date': '2002-09-15', 'expire_date': '2016-02-06',
                 'stage': '制定', 'in_corpus': 'new'},
                {'doc_id': 'ypstl-2016', 'version_no': '2016-02-06',
                 'effective_date': '2016-02-06', 'expire_date': '2019-03-02',
                 'stage': '第一次修订', 'in_corpus': 'new'},
                {'doc_id': 'ypstl-2002', 'version_no': '2019-03-02',
                 'effective_date': '2019-03-02', 'expire_date': '2025-01-20',
                 'stage': '第二次修改（doc_id 沿用制定年码，见 C-015）',
                 'in_corpus': 'existing'},
                {'doc_id': 'ypstl-2024', 'version_no': '2024-12-06',
                 'effective_date': '2025-01-20', 'expire_date': '2026-05-15',
                 'stage': '第三次修改', 'in_corpus': 'existing'},
                {'doc_id': 'ypstl-2026', 'version_no': '2026-01-16',
                 'effective_date': '2026-05-15', 'expire_date': None,
                 'stage': '修订（现行）', 'in_corpus': 'existing'},
            ],
            'gaps': [],
        },
        '互联网药品信息服务管理办法': {
            'versions': [
                {'doc_id': 'hlwy-2004', 'version_no': '2004-07-08',
                 'effective_date': '2004-07-08', 'expire_date': '2017-11-17',
                 'stage': '制定', 'in_corpus': 'new'},
                {'doc_id': 'hlwy-2017', 'version_no': '2017-11-17',
                 'effective_date': '2017-11-17', 'expire_date': '2021-06-30',
                 'stage': '修正', 'in_corpus': 'new'},
                {'doc_id': 'gz-420eaf67b1ae', 'version_no': '2021-06-30',
                 'effective_date': '2021-06-30', 'expire_date': None,
                 'stage': '修正（现行）', 'in_corpus': 'existing'},
            ],
            'gaps': [
                '2021-06-30 修正的决定文本未钉（在档 doc_no 令第26号 待复核，'
                '挂账 C-018）',
            ],
        },
        '药品生产监督管理办法': {
            'versions': [
                {'doc_id': 'ypsc-2004', 'version_no': '2004-08-05',
                 'effective_date': '2004-08-05', 'expire_date': '2017-11-17',
                 'stage': '制定', 'in_corpus': 'new'},
                {'doc_id': 'ypsc-2017', 'version_no': '2017-11-17',
                 'effective_date': '2017-11-17', 'expire_date': '2020-07-01',
                 'stage': '修正', 'in_corpus': 'new'},
                {'doc_id': 'gz-1528e392f540', 'version_no': '2020-01-03',
                 'effective_date': '2020-07-01', 'expire_date': None,
                 'stage': '修订（现行）', 'in_corpus': 'existing'},
            ],
            'gaps': [],
        },
        '医疗器械生产监督管理办法': {
            'versions': [
                {'doc_id': 'ylqxsc-2014', 'version_no': '2014-07-30',
                 'effective_date': '2014-10-01', 'expire_date': '2017-11-17',
                 'stage': '制定', 'in_corpus': 'new'},
                {'doc_id': 'ylqxsc-2017', 'version_no': '2017-11-17',
                 'effective_date': '2017-11-17', 'expire_date': '2022-05-01',
                 'stage': '修正', 'in_corpus': 'new'},
                {'doc_id': 'gz-05faaaa77ab2', 'version_no': '2022-03-10',
                 'effective_date': '2022-05-01', 'expire_date': None,
                 'stage': '修订（现行）', 'in_corpus': 'existing'},
            ],
            'gaps': [],
        },
        '医疗器械经营监督管理办法': {
            'versions': [
                {'doc_id': 'ylqxjy-2014', 'version_no': '2014-07-30',
                 'effective_date': '2014-10-01', 'expire_date': '2017-11-17',
                 'stage': '制定', 'in_corpus': 'new'},
                {'doc_id': 'ylqxjy-2017', 'version_no': '2017-11-17',
                 'effective_date': '2017-11-17', 'expire_date': '2022-05-01',
                 'stage': '修正', 'in_corpus': 'new'},
                {'doc_id': 'gz-0a75859763e7', 'version_no': '2022-03-10',
                 'effective_date': '2022-05-01', 'expire_date': None,
                 'stage': '修订（现行）', 'in_corpus': 'existing'},
            ],
            'gaps': [],
        },
        '药品经营许可证管理办法': {
            'versions': [
                {'doc_id': 'ypjyxk-2004', 'version_no': '2004-02-04',
                 'effective_date': '2004-02-04', 'expire_date': '2017-11-17',
                 'stage': '制定', 'in_corpus': 'new'},
                {'doc_id': 'ypjyxk-2017', 'version_no': '2017-11-17',
                 'effective_date': '2017-11-17', 'expire_date': '2024-01-01',
                 'stage': '修正（已废止）', 'in_corpus': 'new'},
            ],
            'gaps': [
                '语料无现行版：2024-01-01 废止（总局令第84号 药品经营和'
                '使用质量监督管理办法附则），84 号附则原文未单采',
            ],
        },
        '药品进口管理办法': {
            'versions': [
                {'doc_id': 'ypjg-2003', 'version_no': '2003-08-18',
                 'effective_date': '2004-01-01', 'expire_date': '2012-08-24',
                 'stage': '制定', 'in_corpus': 'new'},
                {'doc_id': 'gz-b1e4e863c4d3', 'version_no': '2012-08-24',
                 'effective_date': '2012-08-24', 'expire_date': None,
                 'stage': '修正（现行）', 'in_corpus': 'existing'},
            ],
            'gaps': [],
        },
        '药品经营质量管理规范': {
            'versions': [
                {'doc_id': 'ypgsp-2013', 'version_no': '2012-10-11',
                 'effective_date': '2013-06-01', 'expire_date': '2016-07-13',
                 'stage': '制定', 'in_corpus': 'new'},
                {'doc_id': 'gz-d612e0c0726f', 'version_no': '2016-07-13',
                 'effective_date': '2016-07-13', 'expire_date': None,
                 'stage': '修正（现行）', 'in_corpus': 'existing'},
            ],
            'gaps': [],
        },
        '中华人民共和国疫苗管理法': {
            'versions': [
                {'doc_id': 'ypmfl-2019', 'version_no': '2019-06-29',
                 'effective_date': '2019-12-01', 'expire_date': None,
                 'stage': '制定（现行）', 'in_corpus': 'existing'},
            ],
            'gaps': [
                '截至 2026-12-15 flk 在档唯 2019 制定本，无后续修正',
            ],
        },
    }
    hist['families'] = fams_new
    hist['gaps_note'] = ('缺口与待圈范围见 docs/predictive-power.md 第四节'
                         '与 checks/predictive-power-report.md；'
                         '第二批挂账见 CORRECTIONS.md C-016~C-020')
    with open(os.path.join(C, 'manifest.json'), 'w', encoding='utf-8') as f:
        json.dump(man, f, ensure_ascii=False, indent=2)
        f.write('\n')

    # ---- manifest counts/files 恒等更新（同 build_law_history 口径） ----
    for name in ('documents.jsonl', 'articles.jsonl', 'xrefs.jsonl'):
        p = os.path.join(C, name)
        raw_b = open(p, 'rb').read()
        n = sum(1 for _ in open(p, encoding='utf-8'))
        man['files'][name] = {'sha256': sha256_bytes(raw_b), 'bytes': len(raw_b),
                              'records': n}
    man['generated_at'] = datetime.datetime.now(
        datetime.timezone.utc).strftime('%Y-%m-%dT%H:%M:%SZ')
    man['counts']['documents'] = len(docs)
    man['counts']['articles'] = len(arts) + len(new_arts)
    man['counts']['xrefs'] = len(xr) + len(new_xr)
    lv = {}
    for d in docs:
        lv[d['level']] = lv.get(d['level'], 0) + 1
    man['counts']['levels'] = lv
    with open(os.path.join(C, 'manifest.json'), 'w', encoding='utf-8') as f:
        json.dump(man, f, ensure_ascii=False, indent=1)

    # ---- formalisation.json history 节：新增源逐件钉死
    form_path = os.path.join(REPO, 'formalisation.json')
    form = json.load(open(form_path, encoding='utf-8'))
    hs = form.setdefault('history', {})
    hs['as_of'] = RETRIEVED
    hs['item'] = 144
    srcs = {(s['url'], s['sha256']): s for s in hs.get('sources', [])}
    for nd in new_docs:
        key = (nd['source_url'], nd['source_sha'])
        if key not in srcs:
            srcs[key] = {'url': nd['source_url'], 'retrieved': RETRIEVED,
                         'sha256': nd['source_sha']}
    hs['sources'] = list(srcs.values())
    hs['gaps'] = ('第二批（item 144）：1984 制定本官方源未检得（镜像替代）、'
                  '2013 修正本官方全文未检得（百科转写）、互联网办法 2021 '
                  '修正决定未钉、37 号令所修蛋白同化/食品生产/食品经营许可'
                  '三办法修正本未采（语料外）、84 号附则废止原文未单采')
    with open(form_path, 'w', encoding='utf-8') as f:
        json.dump(form, f, ensure_ascii=False, indent=2)
        f.write('\n')

    print('OK 入库：%d 新文档 / %d 条文 / %d xrefs / 标记 %d 件；'
          'manifest+formalisation 已更新' % (n_total, len(new_arts),
                                              len(new_xr), marked))


if __name__ == '__main__':
    main()
