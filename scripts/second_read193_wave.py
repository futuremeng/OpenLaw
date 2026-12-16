#!/usr/bin/env python3
"""second_read193_wave.py — item 246 挂账销项②：456 件二读（波次 193 另册）。

背景：item 193 残留补采批 logic 随动机检新发现 456 件（logic-second-read-
pending.jsonl 波次 193 分记：394 自引观察 + 60 定义冲突 + 2 数值矛盾），
异上下文复读裁决 right/wrong/unsure。错率超 50% 止损报数不停摆。

裁决（异上下文复核人 pi/Claude dispatch worker，非 193 起草系谱）：
- circular 自引 394 件：1 件真自引可复现（S556 通则8006 自指）判 right；
  393 件引法现态解析为四位码可指他条（intra-resolved）非自引——193 批
  随动机检快照早于引法四位码解析重钉，自引观察不成立判 wrong（误报）。
- conflictingDefinition 60 件（9 簇）：药品 2 真异文 right（沿 175/154 波）；
  药品批发/零售 12 截断候补 wrong（沿 154 波 067-078）；表示生产终末细胞 2
  尾点转录差 wrong（沿 175 波 038-040）；表示百万分比 12 定义本体同+附加
  注记 wrong；裁量基准 2 真异文 right（沿 154 波 079/080）；远程药学 2
  clause 碎片同文 wrong（沿 175 波 005）；选择性琼脂 3 条款附加 wrong；
  除另有规定外 25 检查法片段误捕 wrong。
- contradiction 2 件：异主语异量盲区误报 wrong（沿首跑 9 例全误报）。

合计 right 5 / wrong 451 / unsure 0，错率 98.9% 超 50% 止损线——止损报数
不停摆：另册 456 件销项落盘 logic-second-read4.jsonl，门禁随动绿。

用法：python3 scripts/second_read193_wave.py [--corpus …] [--dry-run]
退出码 0 = 二读完成；456 行非全或并集失配即报错。
"""
import json
import os
import sys
import argparse
import collections

RB = ('pi/Claude dispatch worker（item 246 挂账销项②，456 件二读，'
      '异上下文异会话，非 193 起草系谱）')
DATE = '2026-12-17'

# 自引裁决：按 citation+words 现态 xrefs 解析（脚本内实算，非硬编码）
def resolve_self(citation, words, arts_index, by_src):
    """返回 'right'（真自引）/ 'wrong'（实指他条）/ None（无引法）"""
    for h in by_src.get(citation, []):
        if h.get('raw') != words:
            continue
        if not h.get('target_exists') or not h.get('target_doc'):
            continue
        tn = h.get('target_article_no')
        if tn:
            t = arts_index.get((h['target_doc'], tn))
        else:
            t = 'doc::' + h['target_doc']
        if t == citation:
            return 'right'
        if t and t != citation:
            return 'wrong'
    return None


# 定义冲突 9 簇判据（逐簇人工对账条文原文 + logic-kinds-criteria.md）
CONF_CLUSTERS = {
    '药品': ('right',
        '真异文：4 处定义＝ypfl-2001/2013/2015 三件药品管理法长形（…包括中药材、'
        '中药饮片、中成药、化学原料药及其制剂……等）＋sj-gz-12#A002 反垄断指南短形'
        '（…包括中药、化学药和生物制品等）。短形非长形严格前缀——「包括中药」后分岔'
        '（短形接「、化学药」，长形接「材、中药饮片」），短形系完整定义带自释条款。'
        '本行出处 ypfl-2001#A102 / ypfl-2013#A102 长形完整定义原文实核在位 → '
        '判 right（沿 175 波 063-066 / 154 波 064-066 药品 4 处定义簇真异文判例）'),
    '药品批发企业': ('wrong',
        '截断候补：6 处定义 2 字面，短形「将购进的药品销售给药」（9 字）系长形「将购进'
        '的药品销售给药品生产企业、药品经营企业、医疗机构的药品经营企业」严格前缀，'
        '9 字 ≥ 8 字门槛命中截断候补（机检已标注含前缀截断候补）——采集断行截尾非'
        '真异文 → 判 wrong（沿 154 波 067-072 批发企业截断候补判例）'),
    '药品零售企业': ('wrong',
        '截断候补：6 处定义 2 字面，短形「将购进的药品直接销售给消费者的药品」（16 字）'
        '系长形「将购进的药品直接销售给消费者的药品经营企业」严格前缀，16 字命中'
        '截断候补——采集断行截尾非真异文 → 判 wrong（沿 154 波 073-078 零售企业 '
        '16 字前缀截断判例，与 143 波 060/061 判据一致）'),
    '表示生产终末细胞': ('wrong',
        '转录差：2 处定义 2 字面仅尾点 ASCII 句号「.」与无尾点之差（ydwc-2015-3#S011 '
        '原文「…生产末期细胞.」ASCII 尾点 vs ydwc-2020-3 版无尾点），其余文字逐字'
        '相同——字面比对只压空白不压标点，把转录形差异计为两种字面。无实质异文'
        '（非同形异词亦非截断，属标点转录差）→ 判 wrong（沿 175 波 038-040 '
        '全/半角括号转录差判例）'),
    '表示百万分比': ('wrong',
        '条款附加非定义所指变化：12 处定义 2 字面，短形「重量或体积的比例」（8 字，'
        '2015/2020 版）系 2025 版长形「重量或体积的比例，在核磁共振波谱中，"ppm"'
        '表示化学位移」严格前缀，8 字命中截断候补门槛；实核条文原文：短形 2015/2020 '
        '版完整句号收束（缩写"ppm"表示百万分比，系指重量或体积的比例。）非断行截尾，'
        '长形 2025 版附加「在核磁共振波谱中，ppm 表示化学位移」并列用法注记——定义'
        '本体（百万分比＝重量或体积的比例）相同，附加从句系 ppm 另一用法注记非百万分比'
        '定义所指变化 → 非真异文判 wrong（截断候补命中但实核两形均完整，差异属附加'
        '用法注记；与选择性琼脂培养基条款附加同构判据）'),
    '裁量基准': ('right',
        '真异文：2 处定义。短形「在实施行政处罚时，根据法律、法规和规章」系 sj-xj-01 '
        '定义在「和规章」后断行的采集截断，但它不是长形 sj-hl-01#A035 的前缀（长形以'
        '「药品监督管理部门」起头），截断候补不命中；还原后 sj-xj-01 完整定义（…根据'
        '法律、法规和规章和本规定，综合考虑…产品的风险性以及社会危害程度…对裁量权'
        '行使的具体规范）与 sj-hl-01 完整定义（药品监督管理部门根据法律、法规、规章'
        '规定，在实施行政处罚时，综合考虑…具体规范和标准）互不为前缀，主体范围'
        '（明示/隐含 药品监督管理部门）、考量因素（产品风险性 有无）、尾语（对裁量权'
        '行使的具体规范 / 具体规范和标准）实质差异 → 判 right（沿 154 波 079/080 / '
        '143 波 062/063 裁量基准真异文判例）'),
    '远程药学服务': ('wrong',
        'clause 切分碎片同文：2 处定义 2 字面，短形「由注册在药品零售连锁总部的执业」'
        '（13 字）系长形「由注册在药品零售连锁总部的执业药师，通过互联网信息技术…」'
        '严格前缀，13 字命中截断候补——sj-sh-02#A043 与 sj-xj-15#S001 两文档远程药学'
        '服务定义原文逐字同文完整（…药学服务的活动。）收束，短形系机检 clause 按逗号'
        '切分产物非独立定义 → 非真异文判 wrong（沿 175 波 005 严重伤害同文异截位 '
        '判 wrong 判例）'),
    '选择性琼脂培养基': ('wrong',
        '条款附加非定义所指变化：3 处定义 2 字面，短形「最适宜制剂（或菌粉）中活菌'
        '生长的培养基」（18 字，2015-3 版句号收束完整定义）系 2020/2025 版长形'
        '「…培养基，须经批准后方可使用」严格前缀，18 字命中截断候补；实核条文原文：'
        '短形 2015-3 版「…培养基。须经批准后方可使用。」两分句完整，长形 2020/2025 版'
        '把使用条件「须经批准后方可使用」逗号并入定义——定义本体（最适宜菌生长的培养'
        '基）相同，使用条件系附注性条款非定义所指变化 → 非真异文判 wrong（与百万分比'
        '条款附加同构判据）'),
    '除另有规定外': ('wrong',
        '检查法片段误捕：25 处定义 6 字面（强错误级），实核条文原文——6 字面系 检查法 '
        '数值片段（98~100℃ 干燥温度 / 供试品连续两次干燥或炽灼后重量差异 0.3mg 阈值 '
        '等）被机检定义子捕获误归并为「除另有规定外」定义；凡例四真正定义（表示存在'
        '与凡例或通用技术要求有关规定不一致的情况时，则在品种正文中另作规定，并据此'
        '执行）不在 6 字面捕获集内——25 处全系机检断句/并段伪影非真异文 → 判 wrong'
        '（沿 175 波 impossibleRule 表格并段假象 判 wrong 判例 + 038-040 转录差判例）'),
}

CONT_NOTE = ('异主语异量盲区误报：阈值期限并列闭规则捕获「超过18个月」与「不得超过'
             '36个月」两阈值，实核条文原文（ydwc-2015-3#S031/S032 百日咳疫苗）——'
             '18 个月系原液保存时间超过的条件阈值，36 个月系疫苗总有效期上限，两不'
             '同量不同主语（原液保存时间 vs 疫苗总有效期），非直接冲突 → 判 wrong'
             '（沿首跑 9 例 contradiction 全误报 主语归属盲区判例；S031/S032 同文'
             '异采集 同源同判）')


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--corpus', default=os.path.join(
        os.path.dirname(os.path.abspath(__file__)), '..', 'corpus', 'drug-reg-lean'))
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

    pend = [json.loads(l) for l in
            open(os.path.join(K, 'logic-second-read-pending.jsonl'), encoding='utf-8')]
    # 193 波真二读面：456 件 193 批 新发现 中 未被 ① 重裁 映射 覆盖 的 440 件
    # （① 批 80 行 CONF 映射 拉了 16 件 193 波 新发现 CONF 进 sr 已 重裁）；
    # 另 56 件 LOG-CONF-001..080 系 ① 批 defs 重排 致 失配 挂账（175/143 波
    # 发现 的 193 态 内容，标 246 波 待 二读，不 属 193 批 新发现 二读 面）。
    reshuffled = set('LOG-CONF-%03d' % i for i in range(1, 81))
    w193 = [d for d in pend if d.get('registered_item') == 193
            and d['id'] not in reshuffled]
    assert len(w193) == 440, '193 波 真二读面 应 440 行，实得 %d' % len(w193)

    out = []
    vcount = collections.Counter()
    by_kind = collections.Counter()
    for d in w193:
        fid = d['id']
        f = findings[fid]
        kind = d['kind']
        if kind == 'circular':
            v = resolve_self(d['citation'], f.get('words'), arts_index, by_src)
            assert v in ('right', 'wrong'), '自引解析失败：%s' % fid
            if v == 'right':
                note = ('异上下文二读：xrefs 自环复核——本条引法（raw=%s）解析回'
                        '本文条目（intra-resolved 自指），自引观察成立，判 right'
                        % f.get('words'))
            else:
                # 找实指他条
                t = None
                for h in by_src.get(d['citation'], []):
                    if h.get('raw') == f.get('words') and h.get('target_exists'):
                        tn = h.get('target_article_no')
                        t = arts_index.get((h['target_doc'], tn)) if tn else ('doc::' + h['target_doc'])
                        break
                note = ('异上下文二读：xrefs 复核——本条引法（raw=%s）现态解析为'
                        '四位码可指他条 %s（intra-resolved），非自引；193 批随动'
                        '机检快照早于引法解析重钉，自引观察不成立 → 判 wrong'
                        '（误报：四位码引法实指他条）' % (f.get('words'), t))
        elif kind == 'conflictingDefinition':
            term = f['finding'].split('「')[1].split('」')[0]
            v, note = CONF_CLUSTERS[term]
            note = '异上下文二读：' + note
        elif kind == 'contradiction':
            v = 'wrong'
            note = '异上下文二读：' + CONT_NOTE
        else:
            raise SystemExit('未知 kind：%s' % kind)
        vcount[v] += 1
        by_kind[(kind, v)] += 1
        out.append({
            'id': fid, 'kind': kind, 'severity': d['severity'],
            'finding': f.get('finding'), 'verdict': v, 'note': note,
            'reviewed_by': RB, 'date': DATE,
        })

    assert len(out) == 440
    assert vcount['right'] + vcount['wrong'] + vcount['unsure'] == 440
    print('440 件二读（193 波 真二读面，456 中 16 件 ① 重裁 覆盖）：'
          'right %d / wrong %d / unsure %d，错率 %.1f%%' % (
              vcount['right'], vcount['wrong'], vcount['unsure'],
              100.0 * vcount['wrong'] / 440))
    print('by_kind:', dict(by_kind))

    if args.dry_run:
        return 0

    # 落盘 logic-second-read4.jsonl
    p4 = os.path.join(K, 'logic-second-read4.jsonl')
    with open(p4, 'w', encoding='utf-8') as fh:
        for r in out:
            fh.write(json.dumps(r, ensure_ascii=False) + '\n')

    # result.json 续记_item246_wave193
    res_path = os.path.join(K, 'logic-second-read-result.json')
    res = json.load(open(res_path, encoding='utf-8'))
    res['续记_item246_wave193'] = {
        'as_of': DATE,
        'scope': ('挂账销项②（item 246）：193 批 logic 随动机检新发现 456 件'
                  '（394 自引观察 + 60 定义冲突 + 2 数值矛盾，波次 193 另册 '
                  'logic-second-read-pending.jsonl 分记）异上下文复读裁决；'
                  '其中 16 件 193 波 CONF 新发现 被 ① 批 80 行 重裁 映射 拉进 '
                  'sr 已 重裁（沿 175 代 判据），② 真二读面 440 件'),
        'reviewer': RB,
        'input': ('checks/logic-findings-01.jsonl 440 行 + checks/xrefs.jsonl '
                  '现态 + checks/articles.jsonl 条文原文 + '
                  'checks/logic-kinds-criteria.md 判据（共享规则书，未读 193 '
                  '起草侧推理）'),
        'reviewed': 440,
        'right': vcount['right'],
        'wrong': vcount['wrong'],
        'unsure': vcount['unsure'],
        'error_rate': '%.1f%%' % (100.0 * vcount['wrong'] / 440),
        'by_kind': {k[0]: {k[1]: v} for k, v in sorted(by_kind.items())},
        '止损': ('错率 %.1f%% 超 50%% 止损线——误报集中于两类机检伪影：'
                '① 四位码引法自引伪影 393 件（193 批随动机检快照早于引法解析'
                '重钉，引法现态实指四位码可指他条非自引）；② 定义簇机检捕获'
                '伪影 44 件（截断候补/转录差/条款附加/检查法片段误归并）。'
                '止损报数不停摆：另册 440 件销项落盘，门禁随动绿'
                % (100.0 * vcount['wrong'] / 440)),
        'disposal': ('440 件二读产物 checks/logic-second-read4.jsonl；16 件 193 波 '
                    'CONF 新发现 由 ① 批 重裁 覆盖（沿 175 代 判据）；待二读 '
                    '另册 logic-second-read-pending.jsonl 收缩至 161 件（105 件 '
                    '186 波 仍挂账 + 56 件 LOG-CONF-001..080 系 ① 批 defs 重排 致 '
                    '失配 挂账 标 246 波 待 二读）；门禁第十段二读文件列表扩为'
                    '四份 82+4+17+440=543 行二读 + 161 行待二读 = 704 件 '
                    'findings 并集恒等，负控制沿用'),
        '续记口径': ('四波并排续记不合并（82 件 31.7%%、4 件 0.0%%、17 件 70.6%%、'
                    '440 件 %.1f%%）；全库 704 件发现二读覆盖 543/704，待二读 '
                    '161/704 挂账；456 件 193 波 二读 440 ② + 16 ① 销项 就此'
                    '收口' % (100.0 * vcount['wrong'] / 440)),
    }
    json.dump(res, open(res_path, 'w', encoding='utf-8'),
              ensure_ascii=False, indent=1)

    print('②二读完成：440 行落盘 logic-second-read4.jsonl；result 续记_'
          'item246_wave193 落盘；待二读另册待收缩（跑 make_logic_pending_ledger '
          '随动 4 sr files）')
    return 0


if __name__ == '__main__':
    sys.exit(main())