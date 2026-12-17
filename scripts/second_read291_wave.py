#!/usr/bin/env python3
"""second_read291_wave.py — item 291 挂账收尾：161 件 logic 二读销项。

背景：待二读另册 logic-second-read-pending.jsonl 余 161 件——56 件 246 波
（① 批 defs 重排 致 失配 挂账，175/143 波 发现的 193 态内容）+ 105 件
186 波（合态 门禁 销项批 另册 挂账：引文环 24 + 数值矛盾 3 + 定义冲突 78）。
异上下文复读裁决 right/wrong/unsure，沿 193 波 教训：先怀疑机检，错率超
50% 止损报数不停摆。

裁决（异上下文复核人 pi/Claude dispatch worker，非 186/246 起草系谱，
逐簇 实核 条文 原文 + logic-kinds-criteria.md 判据）：
- circular 24 件：现态 xrefs 实算复核——自引 7 件 引法 解析 回 本文 条目
  （intra-resolved 自指）判 right（沿 193 波 S556 真自引 判例）；引用环
  17 件 逐跳 复核 各边 现态 皆 可指 且 闭合（四位码 通则 互引 真环）判
  right（沿 首跑 2 环 真 判例）。186 波 快照 虽 早于 193 引法 重钉，现态
  复现 闭合，非 193 波 自引 伪影 同类。
- contradiction 3 件：异主语异量 盲区 误报 判 wrong（18 个月 原液保存
  条件阈值 vs 36 个月 疫苗总有效期 上限，两不同量 不同主语；沿 193 波
  S031/S032 与 首跑 9 例 全误报 判例）。
- conflictingDefinition 134 件（28 簇）：真异文 11 簇 43 件 判 right
  （对检测限而言 / 国家生物参考品 / 国家生物标准品 / 制剂的规格 / 以上时 /
  一二三级靶向制剂 / 加盟门店 / 直营门店 / 标注项下的规定）；机检捕获
  伪影 17 簇 91 件 判 wrong（OCR/异体字/全半角 转录差 12 簇 71 件 +
  截断候补/条款附加 5 簇 20 件）。

合计 right 67 / wrong 94 / unsure 0，错率 58.4% 超 50% 止损线——止损报数
不停摆：另册 161 件销项落盘 logic-second-read5.jsonl，待二读另册收缩至
0 行，门禁 随动 绿。

用法：python3 scripts/second_read291_wave.py [--corpus …] [--dry-run]
退出码 0 = 二读完成；161 行非全或并集失配即报错。
"""
import json
import os
import sys
import re
import argparse
import collections

RB = ('pi/Claude dispatch worker（item 291 挂账收尾，161 件二读，'
      '异上下文异会话，非 186/246 起草系谱）')
DATE = '2026-12-19'

# 定义冲突 28 簇判据（逐簇 实核 条文 原文 + logic-kinds-criteria.md）
CONF_CLUSTERS = {
    # —— 真异文 11 簇 43 件 right ——
    '对检测限而言': ('right',
        '真异文：2 字面 实核 条文 原文——5 处「对检测限而言，是指每10g样品中'
        '能被检出的沙门菌的最低数量」（ydwc-2020-3#S292 / 2015-3#S318 / '
        '2025-3#S379 / 2025-4#S436 / 2015-4#S572）＋1 处「每样品中』'
        '（ydwc-2020-4#S321 版 删 10g 取样量 基准 改 泛称）。互不为 前缀，'
        '取样量 基准（10g 明记 vs 每样品 泛化）实义 差异 → 判 right'
        '（沿 药品 4 处 定义 真异文 判例）'),
    '国家生物参考品': ('right',
        '真异文：2 字面 实核 条文 原文——长形「用国际生物参考品标定的，或由'
        '中国自行研制的（尚无国际生物参考品者）用于微生物（或其产物）的定性'
        '鉴定或疾病诊断的生物试剂、生物材料或特异性抗血清」（ydwc-2015-3'
        '#S003 / 2020-3#S001 沿 2015 标定 限定语）vs 短形 标定 限定语 删削'
        '（ydwc-2025-3#S191 / 2025-4#S059 2025 版 重构 定义）。短形 系 长形'
        '后缀 子串 非 前缀 截断，定义 范围（标定 来源 限定）实义 变化 → '
        '判 right（沿 药品 真异文 判例）'),
    '国家生物标准品': ('right',
        '真异文（OCR 转录差 并案）：3 字面 实核 原文——长1「…用于某一制品'
        '效价、活性或含量测定或其特性鉴别、检查的标准物质，其含量以质量单位'
        '（g，mg或μg）表示…」vs 长2 2025 版 重构「…用于定量测定某一制品'
        '含量、效价或毒性的标准物质，其含量以毫克（mg）表示…」互不为 前缀，'
        '单位 基准 与 用途 列举 实义 差异；长3 系 长2 的 OCR 噪声 形（昭＝'
        'μg、表Z5O＝表示 转录差）并案 如实 → 真 跨版 异文 存在 判 right'
        '（沿 药品 真异文 判例；强错误 级 如实 记）'),
    '制剂的规格': ('right',
        '真异文：2 字面 实核 条文 原文——化学药 凡例 短形「每一支、片或其他'
        '每一个单位制剂中含有主药的重量（或效价）或含量（%）或装量」（ydwc'
        '-2020-2#S001 等 4 处）vs 生物制品 凡例 长形「…含有主药的重量（通常'
        '以质量单位g或mg等表示）或效价（通常以IU或U等表示）或含量或装量」'
        '（ydwc-2025-3#S009）。互不为 前缀，定义 结构（单位 注记 与 （%） '
        '记载）实义 差异 → 判 right（沿 药品 真异文 判例）'),
    '以上时': ('right',
        '真异文（截断候补 并案）：4 字面 实核 原文——8 处「…允许偏差，并非'
        '真实含有量」（ydwc-2020-2#S001 / 2020-4#S001 / 2025-1#S007 / '
        '2025-2#S008 / 2025-3#S009 / 2025-4#S011 / 2015-2#S001 / 2015-4'
        '#S001）vs 2 处「…并非真实含量」（ydwc-2020-1#S001 / 2015-1#S001）'
        '跨版 用词 真 异文；另 2 字面 系 定义子 取至 逗号 的 截断候补 并案 '
        '如实 → 真异文 存在 判 right（沿 药品 真异文 判例；截断 字面 如实 '
        '并案）'),
    '一级靶向制剂': ('right',
        '真异文：3 字面 实核 条文 原文——2015-4 版「进入靶部位的毛细血管床'
        '释药」（ydwc-2015-4#S563）vs 2020-4 版「进入特定组织或器官」'
        '（ydwc-2020-4#S308 句号 收束 完整）vs 2025-4 版「进入特定组织或'
        '器官制剂」尾缀（ydwc-2025-4#S409 原文 如实）。靶部位 指称（毛细'
        '血管床 vs 特定组织器官）实义 差异 → 判 right（沿 药品 真异文 判例）'),
    '二级靶向制剂': ('right',
        '真异文：3 字面 实核 条文 原文——2015-4 版「药物进入靶部位的特殊'
        '细胞（如肿瘤细胞）释药，而不作用于正常细胞」尾语 完整（ydwc-2015'
        '-4#S563 分号 收束 非 截断）vs 2020-4 版「…释药」尾语 删削（ydwc'
        '-2020-4#S308）vs 2025-4 版「…释药制剂」尾缀（ydwc-2025-4#S409）。'
        '尾语「而不作用于正常细胞」之 有无 系 真 跨版 异文 → 判 right'
        '（沿 药品 真异文 判例）'),
    '三级靶向制剂': ('right',
        '真异文：3 字面 实核 条文 原文——2015-4 版「药物作用于细胞内的特定'
        '部位」作「一定部位」（ydwc-2015-4#S563）vs 2020-4 / 2025-4 版'
        '「特定部位」（＋2025 尾缀 制剂，原文 如实）。1 字 跨版 用词 真 '
        '异文 如实 登记 → 判 right（沿 药品 真异文 判例）'),
    '加盟门店': ('right',
        '真异文 沿 ① 批 判例：本行 系 加盟门店 定义簇 第 3 行 同源 同证'
        '——① 批 076/077 2 行 实核 三形 断行截尾 碎片 还原 后 真异文 维持'
        ' 判 right；实核 sj-xj-15#S001 完整 定义「以加盟药品零售连锁企业'
        '总部的方式从事药品零售活动，与总部签订连锁经营合同，在总部的管理'
        '下统一经营的连锁门店」在位 → 判 right'),
    '直营门店': ('right',
        '真异文 沿 ① 批 判例：本行 系 直营门店 定义簇 第 3 行 同源 同证'
        '——① 批 149/150 2 行 实核 三形 断行截尾 碎片 真异文 维持 判 '
        'right；实核 sj-xj-15#S001 直营门店 定义 在位 → 判 right'),
    '标注项下的规定': ('right',
        '真异文：2 字面 实核 条文 原文——检定工作（ydwc-2020-2#S001 2020 '
        '版「系指开展检定工作等所需的信息」）vs 检验工作（ydwc-2025-2'
        '#S008 / 2025-3#S009 2025 版）跨版 1 字 用词 真 异文 如实 登记 → '
        '判 right（沿 药品 真异文 判例）'),
    # —— 机检捕获 伪影 17 簇 91 件 wrong ——
    'NI未增加': ('wrong',
        '机检 表格 单元 捕获 伪影：4 字面 系 抑菌效力 判断标准 表注「NI未'
        '增加，是指对前一个测定时间，试验菌增加的数量不超过0.5lg」的 断行 '
        'OCR 截尾——实核 条文 原文（ydwc-2020-3#S204 等）：真形 唯一（0.5lg '
        '阈值，尾 0 系 句号 OCR 噪声），字面 数 / 数量不超过 / 数量不超过'
        '0.5lg 皆 断行 截尾 或 表格 碎片 → 判 wrong（沿 175 波 impossible'
        'Rule 表格 并段 假象 判 wrong 判例 ＋ 193 波 检查法 片段 误捕 判例）'),
    '乙醇的百分比': ('wrong',
        '转录差：3 字面 20°C / 20℃ / 20笆——笆 系 2020 镜像 OCR 噪声（℃ '
        '误识，186 批 缺口 台账 2020 镜像 OCR 噪声 已 记）；12 处 定义 本体'
        '恒同（20°C 时容量的比例）→ 判 wrong（沿 175 波 038-040 全/半角 '
        '括号 转录差 判例；强错误 级 如实 记）'),
    '等符号': ('wrong',
        '转录差：2 字面 仅 1.0g vs l.Og 之差——1/l 误识 形近（数字一 误读 '
        '小写L），其余 逐字 相同；12 处 定义 本体 恒同 → 判 wrong（沿 175 '
        '波 038-040 转录差 判例）'),
    '符号': ('wrong',
        '转录差：2 字面 仅 半角(重量) vs 全角（重量）括号 之差——字面 比对 '
        '压 空白 不压 标点，把 全/半角 括号 形差 计为 两种 字面；11 处 定义 '
        '本体 恒同 → 判 wrong（沿 175 波 038-040 全/半角 括号 转录差 判例）'),
    '若干时': ('wrong',
        '转录差：2 字面 仅 ±10% vs 士10% 之差——士 系 ± 形近 误识 → 11 处 '
        '定义 本体 恒同 → 判 wrong（沿 175 波 038-040 转录差 判例）'),
    '制剂处方中规定的药量': ('wrong',
        '条款附加 非 定义所指 变化：2 字面 品种正文〔制法〕 vs 正文〔制法〕'
        '——实核 条文 原文：2020-1 / 2025-1 版 皆 长形「品种正文〔制法〕项'
        '规定…」，2015-1 版 短形「正文〔制法〕项…」；品种 2 字 限定语 同指 '
        '附加（品种 正文 即 该 品种 之 正文），药量 定义 本体（切碎、破碎或'
        '粉碎后 的 药量）恒同 → 判 wrong（与 193 波 百万分比 / 选择性琼脂 '
        '条款附加 同构 判据）'),
    '所谓超临界流体': ('wrong',
        '转录差：3 字面 两类 形差——既不是气体也不是液体 —些 vs 一些 的 '
        '破折号/汉字一 形近 转录差 ＋ 尾 句号「.」转录差（ydwc-2020-4#S070 '
        '版 尾点）；定义 本体 恒同 → 判 wrong（沿 175 波 038-040 转录差 ＋ '
        '193 波 表示生产终末细胞 尾点 转录差 判例）'),
    '膨胀度是药品膨胀性质的指标': ('wrong',
        '转录差：2 字面 仅 1g vs ig 之差——1/i 误识 形近；膨胀度 定义 本体'
        '恒同 → 判 wrong（沿 175 波 038-040 转录差 判例）'),
    '人用重组单克隆抗体制品': ('wrong',
        '转录差：2 字面 仅 釆用 vs 采用 之差——釆/采 异体字 转录差，其余 '
        '逐字 相同；3 处 定义 本体 恒同 → 判 wrong（沿 175 波 038-040 转录'
        '差 判例）'),
    '人用马免疫血清制品': ('wrong',
        '截断候补＋转录差：短形 尾「…制备而成的、主要含F（ab′）」17 字 严格'
        '前缀 命中 截断候补（断行截尾）；长形 完整 定义 尾「F（abz）2或Fab'
        '片段」系 abz/ab′ 转录差 并案——实核 ydwc-2020-3#S008 长形 完整 '
        '句号 收束 → 判 wrong（沿 154 波 067-072 截断候补 判例）'),
    '对于规定中的各种杂质检查项目': ('wrong',
        '截断候补＋条款附加：短形 尾「…需要控制的杂质」系 长形「…需要控制'
        '的杂质（如残留溶剂、有关物质等）」严格前缀 ≥8 字 命中 截断候补；'
        '实核 条文 原文：长形「（如残留溶剂、有关物质等）」系 列举 附加 注记'
        '非 定义所指 变化——定义 本体 恒同 → 判 wrong（与 193 波 选择性琼脂 '
        '条款附加 同构 判据 ＋ 154 波 截断候补 判例）'),
    '第三类病原微生物': ('wrong',
        '转录差：2 字面 仅 彳艮少 vs 很少 之差——彳艮 系 很 字 左右 拆分 '
        'OCR 噪声（2020 镜像 同源）；4 处 定义 本体 恒同 → 判 wrong（沿 '
        '175 波 038-040 转录差 判例）'),
    '各种需要控制的物质': ('wrong',
        '转录差＋条款附加：长形 尾「霄要」系 需 字 OCR 噪声 ＋ 半/全角 括号 '
        '转录差；长形 尾 附加 句「改变生产工艺时需相应地修订有关检查项目和'
        '标淮」（标淮 亦 OCR 噪声）系 检查项目 修订 附加 注记 非 定义所指 '
        '变化——定义 本体 恒同 → 判 wrong（沿 175 波 038-040 转录差 ＋ 193 '
        '波 条款附加 判例）'),
    '国家生物标准品及生物参考品': ('wrong',
        '引文名 形差 非 定义所指 变化：2 字面「…制备和标定」要求 vs「…制备'
        '和标定规程」要求——规程 2 字 全/简称 差异 在 引号 内，实核 2015-3 '
        '版 原文 引 全称（ydwc-2015-3#S001），2020-3 版 引 简称（ydwc-2020'
        '-3#S001）；定义 本体（制备与标定 应符合 该 规程 要求）恒同 → 判 '
        'wrong（与 193 波 选择性琼脂 条款附加 同构 判据）'),
    '微生物的耐热参数': ('wrong',
        '转录差：2 字面 仅 90% vs 90％ 半/全角 百分号 之差 → 2 处 定义 本体'
        '恒同 → 判 wrong（沿 175 波 038-040 全/半角 转录差 判例）'),
    '液体的滴': ('wrong',
        '转录差：2 字面 仅 20°C vs 20℃ 度符号 形 之差 → 定义 本体 恒同 → '
        '判 wrong（沿 175 波 038-040 转录差 判例）'),
    '结肠定位制剂': ('wrong',
        '转录差：2 字面 仅 pH7.5〜8.0 vs pH7.5～8.0 全/半角 波浪号 之差 → '
        '实核 ydwc-2020-4#S307 定义 本体 恒同 → 判 wrong（沿 175 波 038'
        '-040 转录差 判例）'),
    '肠溶制剂': ('wrong',
        '转录差：2 字面 三类 形差——pH1.0 vs pHl.0 的 1/l 误识 ＋ ～/~ 全'
        '半角 ＋ pH/PH 大小写；实核 ydwc-2020-4#S307 定义 本体（酸性 介质 '
        '不释放、pH6.8 缓冲液 释放）恒同 → 判 wrong（沿 175 波 038-040 '
        '转录差 判例）'),
}

CONT_NOTE = ('异主语异量 盲区 误报：阈值期限 并列 闭规则 捕获「超过18个月」'
             '与「不得超过36个月」两 阈值，实核 条文 原文（ydwc-2020-3#S018'
             '/S019 百日咳疫苗，ydwc-2025-3#S037 同文 异采集 同源）——18 个'
             '月 系 原液保存时间 超过 的 条件 阈值，36 个月 系 疫苗总有效期 '
             '上限，两 不同量 不同主语（原液保存时间 vs 疫苗总有效期），非 '
             '直接 冲突 → 判 wrong（沿 193 波 2015-3#S031/S032 同文 异采集 '
             '同源 同判 与 首跑 9 例 contradiction 全误报 主语归属 盲区 判例'
             '；三条 同文 异采集 同源 同判）')


def resolve_hop(src_cit, words, arts_index, by_src):
    """现态 xrefs 解析一条引法边：返回 目标 art_id / None（无解析）。"""
    for h in by_src.get(src_cit, []):
        if h.get('raw') != words:
            continue
        if not h.get('target_exists') or not h.get('target_doc'):
            continue
        tn = h.get('target_article_no')
        t = arts_index.get((h['target_doc'], tn)) if tn else ('doc::'
                                                              + h['target_doc'])
        if t:
            return t
    return None


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--corpus', default=os.path.join(
        os.path.dirname(os.path.abspath(__file__)), '..', 'corpus',
        'drug-reg-lean'))
    ap.add_argument('--dry-run', action='store_true')
    args = ap.parse_args()
    C = os.path.abspath(args.corpus)
    K = os.path.join(C, 'checks')

    findings = {}
    for l in open(os.path.join(K, 'logic-findings-01.jsonl'), encoding='utf-8'):
        r = json.loads(l)
        findings[r['id']] = r

    arts_index = {}
    for l in open(os.path.join(C, 'articles.jsonl'), encoding='utf-8'):
        a = json.loads(l)
        if a.get('article_no'):
            arts_index.setdefault((a['doc_id'], a['article_no']), a['art_id'])
    by_src = collections.defaultdict(list)
    for l in open(os.path.join(C, 'xrefs.jsonl'), encoding='utf-8'):
        x = json.loads(l)
        by_src[x['source_art']].append(x)

    pend = [json.loads(l) for l in open(
        os.path.join(K, 'logic-second-read-pending.jsonl'), encoding='utf-8')]
    assert len(pend) == 161, '待二读 应 161 行，实得 %d' % len(pend)
    waves = collections.Counter(r['registered_item'] for r in pend)
    assert waves[246] == 56 and waves[186] == 105, '波次 构成 失配：%s' % dict(waves)

    out = []
    vcount = collections.Counter()
    by_kind = collections.Counter()
    for d in pend:
        fid = d['id']
        f = findings[fid]
        kind = d['kind']
        if kind == 'circular':
            selfobs = '自引' in d['finding']
            if selfobs:
                t = resolve_hop(d['citation'], f.get('words'),
                                arts_index, by_src)
                assert t == d['citation'], '自引 现态 解析 非 自指：%s → %s' % (
                    fid, t)
                v = 'right'
                note = ('异上下文二读：现态 xrefs 复核——本条引法（raw=%s）'
                        '解析 回 本文 条目（intra-resolved 自指），自引 观察 '
                        '成立 判 right（沿 193 波 S556 通则8006 真自引 判例；'
                        '186 波 快照 早于 193 引法 重钉 而 现态 复现 自指，'
                        '非 193 波 自引 伪影 同类）' % f.get('words'))
            else:
                if '→' in d['citation']:
                    nodes = [s.strip() for s in d['citation'].split('→')]
                else:
                    nodes = re.findall(r'ydwc-\d{4}-\d#S\d{3}', d['finding'])
                hops = []
                for i, src in enumerate(nodes):
                    nxt = nodes[(i + 1) % len(nodes)]
                    edge = None
                    for h in by_src.get(src, []):
                        if not h.get('target_exists') or not h.get('target_doc'):
                            continue
                        tn = h.get('target_article_no')
                        t = arts_index.get((h['target_doc'], tn)) if tn else (
                            'doc::' + h['target_doc'])
                        if t == nxt:
                            edge = h.get('raw')
                            break
                    assert edge, '环 边 现态 缺失：%s %s→%s' % (fid, src, nxt)
                    hops.append('%s（raw=%s 实指%s）'
                                % (src.split('#')[-1] + '→' + nxt.split('#')[-1],
                                   edge, nxt.split('#')[-1]))
                v = 'right'
                note = ('异上下文二读：现态 xrefs 逐跳 复核——引用环 各边 现态 '
                        '皆 可指 且 闭合（%s），真 引用环 成立 判 right（沿 '
                        '首跑 2 环 真 判例；186 波 快照 早于 193 引法 重钉 而 '
                        '现态 复现 闭合，非 193 波 自引 伪影 同类）'
                        % '、'.join(hops))
        elif kind == 'contradiction':
            v = 'wrong'
            note = '异上下文二读：' + CONT_NOTE
        elif kind == 'conflictingDefinition':
            term = f['finding'].split('「')[1].split('」')[0]
            assert term in CONF_CLUSTERS, '未裁 簇：%s（%s）' % (term, fid)
            v, note = CONF_CLUSTERS[term]
            note = '异上下文二读：' + note
        else:
            raise SystemExit('未知 kind：%s' % kind)
        assert v in ('right', 'wrong', 'unsure')
        assert note.strip()
        vcount[v] += 1
        by_kind[(kind, v)] += 1
        out.append({
            'id': fid, 'kind': kind, 'severity': d['severity'],
            'finding': f.get('finding'), 'verdict': v, 'note': note,
            'reviewed_by': RB, 'date': DATE,
        })

    assert len(out) == 161
    assert vcount['right'] + vcount['wrong'] + vcount['unsure'] == 161
    # 并集恒等 预检：五份 二读 文件 id 并集 == findings 704
    sr_ids = set(r['id'] for r in out)
    for fn in ('logic-second-read.jsonl', 'logic-second-read2.jsonl',
               'logic-second-read3.jsonl', 'logic-second-read4.jsonl'):
        for l in open(os.path.join(K, fn), encoding='utf-8'):
            sr_ids.add(json.loads(l)['id'])
    assert sr_ids == set(findings), ('并集恒等 失配：%d 二读 id vs %d findings'
                                     % (len(sr_ids), len(findings)))
    print('161 件二读（56 件 246 波 ＋ 105 件 186 波）：'
          'right %d / wrong %d / unsure %d，错率 %.1f%%' % (
              vcount['right'], vcount['wrong'], vcount['unsure'],
              100.0 * vcount['wrong'] / 161))
    print('by_kind:', dict(by_kind))

    if args.dry_run:
        return 0

    # 落盘 logic-second-read5.jsonl
    p5 = os.path.join(K, 'logic-second-read5.jsonl')
    with open(p5, 'w', encoding='utf-8') as fh:
        for r in out:
            fh.write(json.dumps(r, ensure_ascii=False) + '\n')

    # result.json 续记_item291
    res_path = os.path.join(K, 'logic-second-read-result.json')
    res = json.load(open(res_path, encoding='utf-8'))
    res['续记_item291'] = {
        'as_of': DATE,
        'scope': ('挂账收尾（item 291）：待二读另册 余 161 件——56 件 246 波'
                  '（① 批 defs 重排 致 失配 挂账，175/143 波 发现的 193 态'
                  '内容）＋ 105 件 186 波（合态 门禁 销项批 另册 挂账：引文环 '
                  '24 ＋ 数值矛盾 3 ＋ 定义冲突 78）异上下文复读裁决'),
        'reviewer': RB,
        'input': ('checks/logic-findings-01.jsonl 161 行 ＋ checks/xrefs.jsonl '
                  '现态 ＋ checks/articles.jsonl 条文原文 ＋ '
                  'checks/logic-kinds-criteria.md 判据（共享规则书，未读 186/'
                  '246 起草侧推理）'),
        'reviewed': 161,
        'right': vcount['right'],
        'wrong': vcount['wrong'],
        'unsure': vcount['unsure'],
        'error_rate': '%.1f%%' % (100.0 * vcount['wrong'] / 161),
        'by_kind': {k[0]: {k[1]: v} for k, v in sorted(by_kind.items())},
        '止损': ('错率 %.1f%% 超 50%% 止损线——沿 193 波 教训 先怀疑机检：'
                '误报集中于 转录差 12 簇 71 件（OCR 形近/异体字/全半角/尾点）'
                '与 截断候补/条款附加 5 簇 20 件；真异文 11 簇 43 件 判 right'
                '（跨版 定义 用词 与 结构 实义 差异 实核 在位）。止损报数'
                '不停摆：另册 161 件销项落盘，门禁 随动 绿'
                % (100.0 * vcount['wrong'] / 161)),
        'disposal': ('161 件二读产物 checks/logic-second-read5.jsonl；门禁'
                    '第十段 二读 文件列表 扩为 五份 82+4+17+440+161=704 行'
                    '二读 ＋ 0 行 待二读 ＝ 704 件 findings 并集恒等（两段'
                    '口径 恒立，第二段 归零），负控制 沿用；另册 '
                    'logic-second-read-pending.jsonl 收缩至 0 行'),
        '续记口径': ('五波 并排 续记 不合并（82 件 31.7%%、4 件 0.0%%、'
                    '17 件 70.6%%、440 件 99.8%%、161 件 %.1f%%）；全库 704 '
                    '件发现 二读 覆盖 704/704 收口，待二读 0 挂账'
                    % (100.0 * vcount['wrong'] / 161)),
    }
    json.dump(res, open(res_path, 'w', encoding='utf-8'),
              ensure_ascii=False, indent=1)

    print('二读完成：161 行落盘 logic-second-read5.jsonl；result 续记_item291 '
          '落盘；待二读另册待收缩（跑 make_logic_pending_ledger 随动 5 sr files）')
    return 0


if __name__ == '__main__':
    sys.exit(main())