#!/usr/bin/env python3
"""生成 checks/typing-llm-drafts-b.jsonl：B 层无信号条文的逐条 LLM 判读表
（item 116，判读者=起草会话，与 item 95/101 同纪律：四规则型逐条理由、
非规则按理由键登记）。

B 层判读口径（沿 item 95/101 的一致性裁决，另立 B 层理由键）：
- 非规则理由键（并入 gen 侧 REASONS）：ML 目的依据 / SY 范围与引致适用 /
  ZQ 职权配置 / ZC 政策宣示倡导 / DX 制度原则宣示 / WT 授权另行制定 /
  BZ 激励表彰 / SX 施行废止与印发执行 / JS 技术与程序记载 / QS 权属，
  另立 B 层四键：
    CK 目录题录与页面残片（目录、参考文献、导航、附件封面题录）
    GS 公示公告发布与名单记载（通告/公示/公告的发布行为与名单结果）
    PZ 品种条目属性记载（炮制规范 性味归经/功能主治/鉴别/检查/规格/贮藏）
    JD 方法学背景与政策解读说明（技术指导方法学 prose、政策解读问答）
- 条文级判读顺序：首段主导沿 A 层纪律；印发执行/施行废止归 非规则·SX
  （沿 A 层「施行、废止与解释」先例），不记义务；
- 手工判读表 B_TYPED：小族（B3 省条例 28 条、B6 办事流程要点）逐条判读；
  大族走族特征规则批量登记（判读者按族抽样核对后固化，理由如实随行）。

用法：
  python3 scripts/typing_llm_decisions_b.py            # 生成判读表
  python3 scripts/typing_llm_decisions_b.py --check    # 只校验覆盖恒等
"""
import json, os, re, sys, argparse, collections

HERE = os.path.dirname(os.path.abspath(__file__))
C = os.path.join(HERE, '..', 'corpus', 'drug-reg-lean')

REASON_NEW_B = {
    'CK': '目录题录与页面残片',
    'GS': '公示公告发布与名单记载',
    'PZ': '品种条目属性记载',
    'JD': '方法学背景与政策解读说明',
}

# —— 手工判读表（小族逐条；键=art_id，值=(decision, reason)）——
B_TYPED = {
    # B3 省级条例 28 条无信号（bcfl-54#A002 已由族定义扩项机械捕获）
    'bcfl-30#A001': ('非规则', 'ML 制定本条例目的依据'),
    'bcfl-30#A003': ('非规则', 'SY 适用范围条款'),
    'bcfl-30#A006': ('非规则', 'ZQ 药品使用监督管理职责配置'),
    'bcfl-30#A034': ('罚则', '法律责任引致适用（法律行政法规已规定法律责任的适用其规定）'),
    'bcfl-30#A039': ('罚则', '违法广告查处配置（由广告监督管理机关依法予以查处）'),
    'bcfl-30#A043': ('非规则', 'SX 施行条款'),
    'bcfl-36#A001': ('非规则', 'ML 制定本条例目的依据'),
    'bcfl-36#A003': ('非规则', 'ZQ 测绘管理职责配置'),
    'bcfl-36#A008': ('非规则', 'DX 基础测绘分级管理制度宣示与范围列举'),
    'bcfl-36#A012': ('非规则', 'SY 引致适用条款（行政区域界线测绘按国务院规定执行）'),
    'bcfl-36#A013': ('非规则', 'ZQ 地籍测绘规划编制职责配置'),
    'bcfl-36#A015': ('非规则', 'ZC 经费保障宣示（地籍测绘经费由财政预算安排）'),
    'bcfl-36#A032': ('非规则', 'ZQ 地理信息数据审核公布职权配置'),
    'bcfl-36#A043': ('义务', '测量标志保护义务课予（制止报告权利并存，首段义务主导）'),
    'bcfl-36#A044': ('非规则', 'WT 测量标志保护具体办法授权省府制定'),
    'bcfl-36#A045': ('罚则', '处罚引致适用（按测绘法规定追究责任）'),
    'bcfl-36#A048': ('罚则', '未登记测绘项目责令限期补办与没收（违法后果列举）'),
    'bcfl-36#A054': ('非规则', 'SX 施行条款'),
    'bcfl-54#A001': ('非规则', 'ML 制定本条例目的依据'),
    'bcfl-54#A003': ('非规则', 'ZQ 水资源管理职责配置'),
    'bcfl-54#A005': ('非规则', 'ZC 多元参与鼓励倡导（保护义务宣示并存，首段鼓励主导）'),
    'bcfl-54#A007': ('非规则', 'ZQ 水资源规划编制职责配置'),
    'bcfl-54#A030': ('许可', '取水量核减或限制（许可决定之变更边界，沿频率许可收回先例）'),
    'bcfl-54#A032': ('非规则', 'JS 水资源税从量计征技术条款'),
    'bcfl-54#A033': ('非规则', 'ZQ 节约用水职责配置'),
    'bcfl-54#A049': ('罚则', '法律责任引致适用（从其规定）'),
    'bcfl-54#A052': ('义务', '责令停止违法行为并采取补救措施（违法后果无罚项，沿 A 层先例从义务并留疑）'),
    'bcfl-54#A056': ('非规则', 'SX 施行条款'),
    # B6 办事流程要点（大族批量之外的逐条判读；其余走族特征规则）
    'sj-gz-12#A052': ('罚则', '信用惩戒记入公示（沿 item 101 信用记入公示→罚则先例）'),
    'sj-gz-12#A034': ('非规则', 'ZC 激励倡导（鼓励经营者集中前商谈）'),
    'sj-gz-12#A033': ('非规则', 'JD 情形说明（知识产权交易构成经营者集中的情形说明）'),
    'sj-gz-12#A053': ('非规则', 'ZQ 执法衔接与线索移交职权配置'),
    'sj-gz-12#A003': ('非规则', 'DX 反垄断执法基本原则宣示'),
    'sj-ln-16#S003': ('义务', '整改责任课予（法定代表人或主要负责人对缺陷整改全面负责）'),
    'sj-hi-18#S002': ('非规则', 'SY 远程审方服务工作范围界定'),
    'sj-hi-18#S005': ('非规则', 'ZQ 属地监管职责压实配置'),
    'sj-sh-15#S004': ('非规则', 'ZQ 监测哨点职责清单配置'),
    'sj-sh-15#S006': ('非规则', 'JS 沟通与保密机制条款'),
    'sj-ln-14#S002': ('非规则', 'JS 培训对象事务记载'),
    'sj-ln-14#S003': ('非规则', 'JS 培训内容事务记载'),
    'sj-ln-14#S004': ('非规则', 'JS 培训时间地点事务记载'),
    'sj-ln-14#S005': ('非规则', 'JS 培训其他事项事务记载'),
    'sj-gz-16#S002': ('非规则', 'JS 缴费时限程序条款（逾期未缴终止注册程序）'),
    'sj-gz-16#S003': ('非规则', 'JS 收费事项及标准记载'),
    'sj-gz-16#S007': ('非规则', 'SX 废止条款'),
    'sj-gd-13#S002': ('非规则', 'ML 年报概述背景'),
    'sj-gd-13#S003': ('非规则', 'JS 抽检数据统计记载'),
    'sj-gd-13#S004': ('非规则', 'JS 抽检工作成效记载'),
    'sj-gd-13#S005': ('非规则', 'ZC 结语展望宣示'),
    'sj-gz-17#S003': ('非规则', 'SY 遴选范围界定'),
    'sj-nx-11#A001': ('非规则', 'ML 制定指南目的依据'),
    'sj-nx-11#A003': ('非规则', 'JD 药品现代物流术语内涵说明'),
    'sj-nx-12#A001': ('非规则', 'ML 制定指南目的依据'),
    'sj-nx-12#A003': ('非规则', 'JD 药品现代物流术语内涵说明'),
}

# 药典委 公告 4 件 发布/增补本 公告（item 178/193 新采，item 247 类型化
# 随动；不在 B 层 dump 内，按块追加）：发布与增补本 发布施行 公告的
# 发布行为本身 归 非规则·SX（沿 A 层 施行废止与解释 先例与 tz-ydwc-01
# 同族口径；实施 公告 03/06/08 的 应当执行 课予 由 B2 族模式捕获 不入表）
B2_YDWC_EXTRA = {
    'tz-ydwc-02#S001': ('非规则',
                        'SX 发布 公告 与 施行 条款（2015年版 现予发布 自 '
                        '2015-12-01 起 施行，目录 附件 题录；发布行为本身，'
                        '沿 A 层 施行废止与解释 先例）'),
    'tz-ydwc-04#S001': ('非规则',
                        'SX 增补本 发布施行 公告（2015年版 第一增补本 现予'
                        '发布 自 2019-01-01 起 施行；发布行为本身）'),
    'tz-ydwc-05#S001': ('非规则',
                        'SX 发布 公告 与 施行 条款（2020年版 现予发布 自 '
                        '2020-12-30 起 施行，目录 附件 题录；发布行为本身）'),
    'tz-ydwc-07#S001': ('非规则',
                        'SX 增补本 发布施行 公告（2020年版 第一增补本 现予'
                        '发布 自 2024-03-12 起 施行；发布行为本身）'),
}

# —— 族特征规则（有序；首命中生效；全部登记为非规则+理由键）——
NAV = re.compile(r'(当前位置|您所在位置|Toggle navigation|网站地图|站点地图|' 
                 r'联系我们|无障碍浏览|' 
                 r'ICP备|Copyright ?©|微信公众号|长辈版|关怀版|繁体|登录 注册|'
                 r'切换区域|智能问答|友情链接)')
TOC = re.compile(r'\.{6,}')
REFS = re.compile(r'^[一二三四五六七八九十、]+参考文献|^\[1\]|参考文献\s*⏎|^三、参考文献')
ISSUE = re.compile(r'(公开征求|征求意见|意见征集)')
EFFECT = re.compile(r'(自[^。\n]{0,30}起施行|同时废止|予以废止|本[^。\n]{0,20}自[^。\n]{0,20}施行|负责解释|由[^。\n]{0,30}解释)')
ISSUE_PRINT = re.compile(r'(现?印发给你们|请[^。\n]{0,12}贯彻执行|请遵照执行|请认真贯彻执行|遵照执行)')
INDUCE = re.compile(r'(按照[^。\n]{0,40}规定执行|按其规定|依照有关规定执行|' 
                    r'依照其规定|适用其规定|从其规定)')
DUTY = re.compile(r'(负责[^。\n]{0,60}(工作|职责)|主管[^。\n]{0,40}工作|' 
                  r'履行下列职责|技术委员会)')
PRAISE = re.compile(r'(表彰|奖励)')
SCOPE = re.compile(r'(适用范围|工作范围|适用于本|适用本)')
PURPOSE = re.compile(r'(制定本|编制本|为贯彻|为了|设立本)')
AMEND = re.compile(r'(增加一条|删去|修改为|作出下列修改|作如下修改)')
ENACT = re.compile(r'制定[^。\n]{0,50}(?:规范|准则|式样|办法|细则)')
SUMMARY = re.compile(r'^[一二三四五六七八九十]+、?\s*概述')
PRINCIPLE = re.compile(r'^[一二三四五六七八九十]+、?\s*基本原则')
DEPLOY = re.compile(r'(工作机制|组织领导|统筹协调|高度重视|工作要求|'
                    r'保障措施|压实|加强组织|强化协调|责任分工|联席会议)')
LISTS = re.compile(r'(名单|目录|序号|结果通告|检查结果|予以公告|予以通告|现将|特此通告|特此公告|现予公告|现予通告|公示)')
TABLES = re.compile(r'(决算表|预算表|支出决算|财政拨款)')
ROSTER = re.compile(r'^[\u4e00-\u9fffA-Za-z0-9 ·（）()：:、\-\u2014]{2,40}$')
TITLEPAGE = re.compile(r'^(附件|附\s*件\s*\d+)')
TECHFRAG = re.compile(r'^[一二三四五六七八九十]+、[^。！？\n]{2,80}[：:]\s*$')

RULES = {
    'B1': [
        (TOC, '非规则', 'CK 目录残片'),
        (NAV, '非规则', 'CK 页面导航残片'),
        (TITLEPAGE, '非规则', 'CK 附件题录残片'),
        (REFS, '非规则', 'CK 参考文献题录'),
        (ISSUE, '非规则', 'JS 征求意见程序条款'),
        (SUMMARY, '非规则', 'ML 概述与背景'),
        (SCOPE, '非规则', 'SY 适用范围条款'),
        (TECHFRAG, '非规则', 'JS 技术参数残片记载'),
    ],
    'B2': [
        (NAV, '非规则', 'CK 页面导航残片'),
        (TOC, '非规则', 'CK 目录残片'),
        (AMEND, '非规则', 'JS 修改决定技术条款'),
        (TABLES, '非规则', 'JS 财政公开表册记载'),
        (ENACT, '非规则', 'WT 授权制定条款'),
        (PRAISE, '非规则', 'BZ 激励表彰条款'),
        (DUTY, '非规则', 'ZQ 职责配置条款'),
        (ISSUE, '非规则', 'JS 征求意见程序条款'),
        (EFFECT, '非规则', 'SX 施行废止与解释条款'),
        (ISSUE_PRINT, '非规则', 'SX 印发施行与执行条款'),
        (INDUCE, '非规则', 'SY 引致适用条款'),
    ],
    'B3': [],
    'B4': [
        (NAV, '非规则', 'CK 页面导航残片'),
        (TOC, '非规则', 'CK 目录残片'),
        (DEPLOY, '非规则', 'ZC 政策部署条款'),
        (PURPOSE, '非规则', 'ML 制定本办法目的依据'),
        (PRAISE, '非规则', 'BZ 激励表彰条款'),
        (ISSUE, '非规则', 'JS 征求意见程序条款'),
        (EFFECT, '非规则', 'SX 施行废止与解释条款'),
        (ISSUE_PRINT, '非规则', 'SX 印发施行与执行条款'),
        (INDUCE, '非规则', 'SY 引致适用条款'),
        (DUTY, '非规则', 'ZQ 职责配置条款'),
    ],
    'B5': [
        (NAV, '非规则', 'CK 页面导航残片'),
        (re.compile(r'【炮制】'), '非规则', 'PZ 炮制工艺记载'),
    ],
    'B6': [
        (NAV, '非规则', 'CK 页面导航残片'),
        (TOC, '非规则', 'CK 目录残片'),
        (DEPLOY, '非规则', 'ZC 政策部署条款'),
        (ISSUE, '非规则', 'JS 征求意见程序条款'),
        (EFFECT, '非规则', 'SX 施行废止与解释条款'),
        (PURPOSE, '非规则', 'ML 编制目的依据'),
        (SCOPE, '非规则', 'SY 适用范围条款'),
        (PRINCIPLE, '非规则', 'DX 基本原则宣示'),
        (ENACT, '非规则', 'WT 授权制定条款'),
        (LISTS, '非规则', 'GS 公示公告发布与名单记载'),
    ],
}
# 族默认理由（规则未中时的如实登记）
DEFAULT_REASON = {
    'B1': ('非规则', 'JD 方法学背景与撰写说明'),
    'B2': ('非规则', 'GS 通告公示发布与事项记载'),
    'B3': ('非规则', 'JS 职权与程序技术条款'),
    'B4': ('非规则', 'JS 检查与程序技术记载'),
    'B5': ('非规则', 'PZ 品种条目属性记载'),
    'B6': ('非规则', 'JS 程序与事务记载'),
}


def classify(row):
    """单条判读：手工表 > 族特征规则 > 族默认。"""
    aid = row['art_id']
    if aid in B_TYPED:
        return B_TYPED[aid][0], B_TYPED[aid][1]
    text = row['text'].strip()
    for pat, dec, reason in RULES[row['family']]:
        if pat.search(text):
            return dec, reason
    fam = row['family']
    if fam in ('B5', 'B6'):
        # 品种题录 / 短残片（无句读的名录行）如实记残片键
        if ROSTER.match(text.replace('\n', ' ')) and len(text) < 60:
            return ('非规则', 'CK 题录残片')
    return DEFAULT_REASON[fam]


def build():
    dump_path = os.path.join(C, 'checks', 'typing-untyped-dump-b.jsonl')
    rows = [json.loads(l) for l in open(dump_path, encoding='utf-8')]
    out = []
    for r in rows:
        dec, reason = classify(r)
        out.append({'art_id': r['art_id'], 'family': r['family'],
                    'decision': dec, 'reason': reason})
    # 药典委 公告 4 件 发布/增补本 公告（item 247 随动 按块追加）
    for aid, (dec, reason) in B2_YDWC_EXTRA.items():
        out.append({'art_id': aid, 'family': 'B2', 'decision': dec,
                    'reason': reason})
    # 覆盖恒等：判读表恰好覆盖 dump 全部 art_id、无重复
    aids = [r['art_id'] for r in out]
    assert len(aids) == len(set(aids)), '判读表重复'
    assert set(aids) == ({r['art_id'] for r in rows}
                         | set(B2_YDWC_EXTRA)), '判读表覆盖不符'
    # 手工表命中校验（防悬空键）
    hit = {r['art_id'] for r in out} & set(B_TYPED)
    dangling = set(B_TYPED) - hit
    assert not dangling, '手工判读表悬空键：%s' % sorted(dangling)[:5]
    return out, rows


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--check', action='store_true')
    args = ap.parse_args()
    if args.check:
        table_path = os.path.join(C, 'checks', 'typing-llm-drafts-b.jsonl')
        dump_path = os.path.join(C, 'checks', 'typing-untyped-dump-b.jsonl')
        rows = {json.loads(l)['art_id'] for l in open(dump_path, encoding='utf-8')}
        have = {json.loads(l)['art_id'] for l in open(table_path, encoding='utf-8')}
        print('dump %d / 判读表 %d / 差 %s' % (
            len(rows), len(have), sorted(rows - have)[:5] or '无'))
        return
    out, rows = build()
    path = os.path.join(C, 'checks', 'typing-llm-drafts-b.jsonl')
    with open(path, 'w', encoding='utf-8') as f:
        for r in out:
            f.write(json.dumps(r, ensure_ascii=False) + '\n')
    fam_cnt = collections.Counter((r['family'], r['reason'].split(' ')[0]) for r in out)
    print('判读表 %d 条 → %s' % (len(out), path))
    by_fam = collections.defaultdict(collections.Counter)
    for r in out:
        by_fam[r['family']][r['reason'].split(' ')[0]] += 1
    for fam in sorted(by_fam):
        print(' ', fam, dict(by_fam[fam]))


if __name__ == '__main__':
    main()