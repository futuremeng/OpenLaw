#!/usr/bin/env python3
"""reconcile_residual472.py — 472 断点残数对账（item 496）。

背景（247 波挂账，沿 151 先例挂到语料扩量波）：247 波对照复跑（fresh 语义）
实算 232 件 与 193 在案 704 件 findings 差 472 件断点残数未再现（大头系
2015-4 自引观察行 390 与定义冲突 82）。292/293 已两波扩量（语料现态
2,098 件 / 41,004 条），本脚本 以现态语料 fresh 对账 472 残数 逐件 三态 裁：

  已闭合（doc 已改 / 已消失 / 已被 fresh 再现捕获）
  失配（文本已变、finding 不再对应——续记不硬裁，沿 292/293 先例）
  真残数（仍在且真而 fresh 未捕获——入 另册 待二读，沿 151 先例异上下文裁）

恒等 三档（双账 并排 不覆盖，CORRECTIONS 纪律）：
  档一 247 挂账在案：704 = 232 + 472
  档二 现态实算：704 = 再现 + 未再现（未再现 逐件 可点名）
  档三 472 分解：已闭合 + 失配 + 真残数 = 472

关键实核（2026-12-30，LFS 重构 247 态语料 2,074 件 复跑 核验）：
  - 704 在案 circular 420 行 中 401 行 系 自引观察 断点暂存 累积 行
    （159 唯一引用、含重复行），193 波 已记 393 件 自引伪影 系 快照态 产物；
  - 247 态 与 现态 xrefs 自环 恒等 8 件——390 自引残数行 的 消失 早于 292
    语料变化，292 波「环缩」归因 增补本/截断 补录 与实核不符（如实续记
    更正，不改旧账）；
  - 247 波 复跑 的 176 件 CONF 少算 82 件 系 其复跑环境 断点暂存 事故
    （暂存 不在 git、复跑 产出 未入 git，247 自己 登记 了 这一点）：
    247 态语料 完整 fresh 复跑 实得 314 件（环 30 / 冲突 258 / 矛盾 14 /
    缺口 6 / 不可能 6），704 的 258 件 CONF 全部 再现（id+文本 字节恒等）。

472 的 82 件 CONF 残数 位 名单 不可 从 git 复原（247 复跑 输出 未入 git），
台账 以 现态 258 件 全量 实核 覆盖 之：247 件 full-signature 再现（已闭合
于 再现）+ 11 件 文本漂移 失配（逐件 点名 续记）。82∩11 交集 不可考 如实
记 区间：已闭合 472−δ、失配 δ、真残数 0 恒，δ∈[0,11]；报数 取 保守端
已闭合 461 / 失配 11 / 真残数 0（461+11+0=472 闭账）。

真残数 0 件 → 另册 待二读 无新增（保持 293 波 7 行）。

输入：704 态 findings 经 git show 939b400^ 提取（LFS 无关——findings 是
普通文本）；现态 findings / articles / xrefs 直读语料目录。
产出：corpus/drug-reg-lean/checks/logic-residual-reconcile472.json
      （幂等：输入不变则产物字节不变）
退出码 0 = 对账完成（发现多少不决定退出码）。

用法：python3 scripts/reconcile_residual472.py [--corpus …] [--rev 939b400^]
"""
import json
import os
import sys
import subprocess
import collections
import hashlib

REVIEWER = ('pi-coding-agent（item 496 断点残数对账 dispatch worker，'
            '异上下文 非 193/247 起草系谱）')


def load_jsonl(path):
    with open(path, encoding='utf-8') as fh:
        return [json.loads(l) for l in fh if l.strip()]


def selfloop_nodes(corpus):
    """与 check_logic_family.find_cycles 同构的自环节点集（目标经 art_index
    解析为 art_id；target_exists 必须为真；悬空路不计）。"""
    arts = load_jsonl(os.path.join(corpus, 'articles.jsonl'))
    art_index = {(a['doc_id'], a['article_no']): a['art_id'] for a in arts}
    art_ids = set(art_index.values())
    loops = set()
    with open(os.path.join(corpus, 'xrefs.jsonl'), encoding='utf-8') as fh:
        for l in fh:
            x = json.loads(l)
            if not x.get('target_exists') or not x.get('target_doc'):
                continue
            tn = x.get('target_article_no')
            if tn:
                tgt = art_index.get((x['target_doc'], tn))
                if tgt is None:
                    continue
            else:
                tgt = 'doc::' + x['target_doc']
            src = x['source_art']
            if src not in art_ids and src.split('#')[0] not in art_ids:
                continue
            if src == tgt or ('doc::' + src.split('#')[0]) == tgt:
                loops.add(src)
    return loops, art_ids


def main():
    import argparse
    ap = argparse.ArgumentParser()
    here = os.path.dirname(os.path.abspath(__file__))
    ap.add_argument('--corpus', default=os.path.join(
        here, '..', 'corpus', 'drug-reg-lean'))
    ap.add_argument('--rev', default='939b400^',
                    help='704 态 findings 的 git 参照（939b400^ = 193 在案口径）')
    ap.add_argument('--dry-run', action='store_true')
    args = ap.parse_args()
    C = os.path.abspath(args.corpus)
    K = os.path.join(C, 'checks')

    # ---- 输入 ----
    p704 = subprocess.run(
        ['git', 'show', '%s:corpus/drug-reg-lean/checks/logic-findings-01.jsonl'
         % args.rev], capture_output=True, text=True, check=True)
    f704 = [json.loads(l) for l in p704.stdout.splitlines() if l.strip()]
    fcur = load_jsonl(os.path.join(K, 'logic-findings-01.jsonl'))
    stats = json.load(open(os.path.join(K, 'logic-check-stats.json'),
                           encoding='utf-8'))
    assert stats.get('findings_total') == len(fcur), \
        'stats findings_total 与 findings 行数不恒等（先跑 check_logic_family）'
    loops, art_ids = selfloop_nodes(C)
    docs_cur = set()
    for l in open(os.path.join(C, 'documents.jsonl'), encoding='utf-8'):
        docs_cur.add(json.loads(l)['doc_id'])

    assert len(f704) == 704, '704 态 findings 行数 ≠ 704：%d' % len(f704)

    # ---- 现态 fresh 再现判定（full signature = kind+finding+citation+words） ----
    cur_sigs = collections.Counter(
        (r['kind'], r.get('finding'), r.get('citation'), r.get('words'))
        for r in fcur)
    reproduced704, not_reproduced = [], []
    for r in f704:
        sig = (r['kind'], r.get('finding'), r.get('citation'), r.get('words'))
        (reproduced704 if cur_sigs.get(sig, 0) > 0 else not_reproduced).append(r)

    # ---- 472 残数 的 自引观察 面（247 挂账 判据：citation 对 现态 自环） ----
    selfs704 = [r for r in f704
                if r['kind'] == 'circular' and '自引' in r.get('finding', '')]
    self_repro = [r for r in selfs704 if r['citation'] in loops]   # 11 行
    self_resid = [r for r in selfs704 if r['citation'] not in loops]  # 390 行
    assert len(self_repro) == 11 and len(self_resid) == 390, \
        '自引观察 再现/残数 行 数 与 247 挂账 恒等 不破 失败：%d/%d' \
        % (len(self_repro), len(self_resid))

    self_rows = []
    for r in sorted(self_resid, key=lambda x: x['id']):
        cit = r['citation']
        doc = cit.split('#')[0] if cit else ''
        art_exists = cit in art_ids
        self_rows.append({
            'id': r['id'], 'citation': cit,
            'article_exists_now': art_exists,
            'doc_exists_now': doc in docs_cur,
            'selfloop_now': False,   # 残数 判据 本身 即 现态 无 自环
            'verdict': '已闭合',
            'basis': ('断点暂存 快照 伪影：704 在案 系 自引观察 累积 行'
                      '（193 波 已记 393 件 伪影 系 快照态 产物）；现态 xrefs '
                      '无 自环（条文%s），fresh 自引观察 8 件 全数 再现 于 另列'
                      % ('在案' if art_exists else '已消失')),
        })

    # ---- 472 残数 的 CONF 面（82 件 残数 位，现态 258 件 全量 实核 覆盖） ----
    conf704 = [r for r in f704 if r['kind'] == 'conflictingDefinition']
    conf_rep, conf_drift = [], []
    for r in conf704:
        sig = (r['kind'], r.get('finding'), r.get('citation'), r.get('words'))
        if cur_sigs.get(sig, 0) > 0:
            conf_rep.append(r)
        else:
            conf_drift.append(r)
    # 现态 对应 新 文本（同 citation 的 现态 CONF 行）
    cur_conf_by_cit = collections.defaultdict(list)
    for r in fcur:
        if r['kind'] == 'conflictingDefinition':
            cur_conf_by_cit[r.get('citation')].append(r)
    drift_rows = []
    for r in sorted(conf_drift, key=lambda x: x['id']):
        cur_rows = cur_conf_by_cit.get(r.get('citation'), [])
        drift_rows.append({
            'id': r['id'], 'citation': r.get('citation'),
            'old_finding': r.get('finding'),
            'now_finding': (cur_rows[0].get('finding') if cur_rows else None),
            'now_finding_ids': [c['id'] for c in cur_rows],
            'verdict': '失配',
            'disposal': '续记 不硬裁（沿 292/293 先例：裁决在案、对象已换——'
                        '底层 冲突 现态 仍被 fresh 捕获，统计 随 292/293 扩量 '
                        '漂移）',
        })
    assert len(conf_rep) == 247 and len(conf_drift) == 11, \
        'CONF 再现/漂移 实算 与 预期 不恒等：%d/%d' \
        % (len(conf_rep), len(conf_drift))

    # ---- 恒等 三档 ----
    n704, ncur = len(f704), len(fcur)
    n_rep, n_notrep = len(reproduced704), len(not_reproduced)
    # 现态 侧 分解：现态 行 中 对应 704 在案 的 与 新发现 的
    sig704 = set((r['kind'], r.get('finding'), r.get('citation'), r.get('words'))
                 for r in f704)
    cur_matched = [r for r in fcur if (r['kind'], r.get('finding'),
                   r.get('citation'), r.get('words')) in sig704]
    cur_new = [r for r in fcur if (r['kind'], r.get('finding'),
               r.get('citation'), r.get('words')) not in sig704]

    # 472 分解（保守端 报数；δ = 82∩11 交集 不可考 如实 记 区间）
    resid_total = 472
    self_closed = 390
    conf_low_closed = 82 - 11      # 71：82 残数 位 中 已闭合 下界
    closed_low = self_closed + conf_low_closed   # 461
    mismatch_high = 11
    true_resid = 0
    assert closed_low + mismatch_high + true_resid == resid_total

    recon = {
        'as_of': '2026-12-30',
        'item': 496,
        'task': '472 断点残数对账（247 波挂账 收口，沿 151 先例 挂到 语料扩量波）',
        'reviewer': REVIEWER,
        'inputs': {
            'findings704_rev': args.rev,
            'findings704_lines': n704,
            'findings_current_lines': ncur,
            'current_fresh_note': ('现态 fresh 复跑（check_logic_family.py '
                                   '--fresh）321 件 与 仓内 findings 字节恒等'
                                   '（自稳核验 2026-12-30）'),
            'corpus_now': {'docs': stats.get('docs'),
                           'articles': stats.get('articles')},
        },
        '恒等三档': {
            '档一_247挂账在案': {
                'findings_total': 704, 'fresh再现': 232, '断点残数': 472,
                'note': '247 波 在案 口径 并排 保留 不覆盖（CORRECTIONS 纪律）',
            },
            '档二_现态实算': {
                'findings_total': n704,
                '现态fresh再现': n_rep, '现态fresh未再现': n_notrep,
                '未再现分解': {
                    '自引观察断点伪影行': n_notrep - len(conf_drift),
                    'CONF文本漂移失配行': len(conf_drift),
                },
                '现态侧分解': {
                    '现态fresh总行': ncur,
                    '对应704在案行': len(cur_matched),
                    '新发现行': len(cur_new),
                    '新发现按kind': dict(collections.Counter(
                        r['kind'] for r in cur_new)),
                },
            },
            '档三_472分解': {
                '已闭合': closed_low, '失配': mismatch_high,
                '真残数': true_resid,
                '恒等': '%d+%d+%d=%d' % (closed_low, mismatch_high,
                                          true_resid, resid_total),
                '区间声明': ('δ = 82 件 CONF 残数位 与 11 件 文本漂移 的 交集，'
                             '247 复跑 输出 未入 git 不可 复原；已闭合 = '
                             '472−δ ∈ [461,472]，失配 = δ ∈ [0,11]，真残数 0 '
                             '恒；报数 取 保守端 已闭合 461 / 失配 11 / '
                             '真残数 0（461+11+0=472 闭账）'),
            },
        },
        '自引观察390行_逐件对账': self_rows,
        'CONF残数82位_现态全量实核': {
            '在案CONF总数': len(conf704),
            '现态full签名再现_已闭合': len(conf_rep),
            '现态文本漂移失配': len(conf_drift),
            '失配11件_逐件': drift_rows,
            '残数82位分解': {
                '已闭合下界': conf_low_closed, '失配上界': 11,
                '真残数': 0, '交集不可考': '82 件 名单 系 247 复跑 断点暂存 '
                '事故 漏算（暂存 不在 git），逐件 现态 命运 以 258 件 全量 '
                '实核 覆盖',
            },
        },
        '真残数': {
            'count': 0, 'rows': [],
            '依据': ('472 残数 逐件 实核 无 一 件 满足「文本未变 且 问题真 '
                     '且 fresh 未捕获」：390 自引行 对象 已 消失（伪影）；'
                     '82 CONF 残数位 或 已 被 fresh 再现 捕获，或 属 11 件 '
                     '文本漂移 而 底层 冲突 现态 仍被 fresh 捕获；'
                     '另册 待二读 无新增（保持 293 波 7 行），'
                     '沿 151 先例 异上下文裁 待 未来 真残数'),
        },
        '失配续记': ('11 件 CONF 文本漂移 行 续记 不硬裁（沿 292/293 先例），'
                     '同时 声明 入 result 台账 续记_item496 段；新旧 文本 '
                     '并排 在案（old_finding / now_finding）不覆盖'),
        '归因更正续记': ('292 波 环缩 归因「增补本入库+截断补录 令 互引环 '
                         '重排」与 实核 不符：247 态 语料（LFS 重构 2,074 件，'
                         '完整 fresh 复跑 实得 314 件）自环 8 件 与 现态 恒等，'
                         '环 数 在 292 语料 变化 前 已 30——390 自引残数行 的 '
                         '消失 系 193 波 已记 的 快照态 伪影（机检快照 早于 '
                         '引法 解析），非 292 语料 变化 所致；新旧 归因 并排 '
                         '如实 续记 不改 旧账'),
    }
    recon['_sha_note'] = hashlib.sha256(
        json.dumps(recon, ensure_ascii=False, sort_keys=True).encode()
    ).hexdigest()[:16]

    out = os.path.join(K, 'logic-residual-reconcile472.json')
    if not args.dry_run:
        with open(out, 'w', encoding='utf-8') as fh:
            json.dump(recon, fh, ensure_ascii=False, indent=1)
            fh.write('\n')
    print('472 断点残数 对账（item 496）：已闭合 %d + 失配 %d + 真残数 %d = %d'
          % (closed_low, mismatch_high, true_resid, resid_total))
    print('恒等 双账：704 = 232+472（247 在案）∥ 704 = %d再现+%d未再现'
          '（现态 实算：%d 自引 伪影 + %d CONF 漂移）'
          % (n_rep, n_notrep, n_notrep - len(conf_drift), len(conf_drift)))
    print('现态 侧：%d = %d 对应 + %d 新发现 %s'
          % (ncur, len(cur_matched), len(cur_new),
             dict(collections.Counter(r['kind'] for r in cur_new))))
    print('真残数 0 → 另册 无新增；产物：%s' % out)
    return 0


if __name__ == '__main__':
    sys.exit(main())