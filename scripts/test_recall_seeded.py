#!/usr/bin/env python3
"""test_recall_seeded.py — item 97 第 5 条：seeded 埋错召回 + 负控制。

seeded 埋错（STANDARDS §5 recall 法一）：复制语料按已知方式破坏，跑检查，
按 kind 报捕获率（与 scripts/test_seeded_faults.py 的固定 3 例并存，本脚本
面向 family×kind 的捕获率报表）：
  seed-A 删被引条    删 ypfl-2019 第五十二条 → 悬空新增 3 处，回归门红
                     （danglingRef 捕获）
  seed-B 去后缀      合并文 art_id 去 .数字 后缀 → designationsUnique 定理红
                     （duplicateDesignation 捕获）
  seed-C 改条号(悬空→存在)  悬空引用改指存在的条号 → 故障计数下降，回归门红
                     （danglingRef 二次捕获）
  seed-D 改条号(已解析)     已解析引用改指另一存在条号 → 参照图无变化，
                     Lean 层漏检；语料门禁第 8 段 raw 与条号一致检捕获
                     （figureSlip 机械化可查面，阶段五 item 110；纯语义
                     盲区边界见 report-10）

负控制（STANDARDS §5 predictive power 配套）：内置错误声明，内核必须拒绝——
  NC-1 danglingInternal  declared 故障清单删一条 → 定理红
  NC-2 externalIndex     待采索引删一条 → 定理红
  NC-3 danglingInternal  declared 故障标签改错 → 定理红
  NC-4 designationsUnique 去后缀重复条号（同 seed-B 机理，作为内核拒绝例）

用法：python3 scripts/test_recall_seeded.py [--corpus corpus/drug-reg-lean]
退出码 0 = 四例埋错按预期捕获 + 4 例负控制全红。
stdout 末尾 JSON = 各 kind 捕获率（docs/standards-alignment.md 引）。
"""
import json
import os
import re
import sys
import shutil
import subprocess
import tempfile
import argparse
import collections

HERE = os.path.dirname(os.path.abspath(__file__))


def find_tool():
    import glob
    for b in sorted(glob.glob(os.path.expanduser('~/.elan/toolchains/*/bin')),
                    key=os.path.getmtime, reverse=True):
        cand = os.path.join(b, 'lean')
        if os.path.exists(cand):
            return cand
    exe = shutil.which('lean')
    if exe:
        return exe
    cand = os.path.expanduser('~/.elan/bin/lean')
    return cand if os.path.exists(cand) else None


def read_lines(p):
    with open(p, encoding='utf-8') as f:
        return f.readlines()


def write_lines(p, ls):
    with open(p, 'w', encoding='utf-8') as f:
        f.writelines(ls)


def fresh_corpus(C, tmp):
    os.makedirs(os.path.join(tmp, 'corpus'), exist_ok=True)
    for name in ['documents.jsonl', 'articles.jsonl', 'xrefs.jsonl']:
        shutil.copy(os.path.join(C, name), os.path.join(tmp, 'corpus', name))
    return os.path.join(tmp, 'corpus')


def gen_stats(corpus):
    r = subprocess.run([sys.executable, os.path.join(HERE, 'gen_lean_corpus.py'),
                        '--corpus', corpus, '--check-only'],
                       capture_output=True, text=True, timeout=180)
    assert r.returncode == 0, '生成器跑失败：%s' % r.stderr[:300]
    return json.loads(r.stdout)


def find_module(lean_dir, need_internal_faults=False, need_external_index=False):
    """挑一个含内部故障声明 / 待采索引声明的模块。"""
    d = os.path.join(lean_dir, 'DrugReg')
    for f in sorted(os.listdir(d)):
        if not f.endswith('.lean'):
            continue
        src = open(os.path.join(d, f), encoding='utf-8').read()
        m = re.search(r'def internalFaultsDeclared : List Fault := \[(.+?)\]', src)
        e = re.search(r'def externalIndexDeclared : List PendingEntry := \[(.+?)\]', src)
        # 阶段五（item 110）修：声明清单必须非空才可选——item 94 新增 Bcfl 码系
        # 分片按字母序在前且待采索引为空，旧逻辑选中后 drop_entry 正则无的可改，
        # 负控制变恒绿失效（NC-2 实测捕获）。
        if need_internal_faults and m and m.group(1).strip():
            return os.path.join(d, f), 'internal', m
        if need_external_index and e and e.group(1).strip():
            return os.path.join(d, f), 'external', e
    return None, None, None


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--corpus', default=os.path.join(HERE, '..', 'corpus', 'drug-reg-lean'))
    args = ap.parse_args()
    C = os.path.abspath(args.corpus)
    baseline = json.load(open(os.path.join(C, 'checks', 'triage-baseline.json'),
                              encoding='utf-8'))
    results = []   # (名称, kind, caught: bool/None, detail)

    lean_tool = find_tool()

    # ---- seed-A 删被引条 → danglingRef 捕获（回归门）
    with tempfile.TemporaryDirectory() as tmp:
        cp = fresh_corpus(C, tmp)
        arts = [l for l in read_lines(os.path.join(cp, 'articles.jsonl'))
                if '"ypfl-2019#A052"' not in l]
        write_lines(os.path.join(cp, 'articles.jsonl'), arts)
        stats = gen_stats(cp)
        caught = (stats['faults'] != baseline['lean_faults']
                  or stats['refs']['total'] != baseline['lean_refs']['total'])
        results.append(('seed-A 删被引条', 'danglingRef', caught,
                        'faults %s vs 基线 %s' % (stats['faults'], baseline['lean_faults'])))

    # ---- seed-C 悬空引用改指存在条号 → danglingRef 二次捕获
    # 选目标文档确有非空条号表的悬空引用（节结构文档全空串不算），
    # 改指该表首条 → 悬空消除，S001 计数下降，回归门红。
    nums_by_doc = collections.defaultdict(list)
    for a in [json.loads(l) for l in
              read_lines(os.path.join(C, 'articles.jsonl'))]:
        if a.get('article_no'):
            nums_by_doc[a['doc_id']].append(a['article_no'])
    with tempfile.TemporaryDirectory() as tmp:
        cp = fresh_corpus(C, tmp)
        changed = 0
        lines = read_lines(os.path.join(cp, 'xrefs.jsonl'))
        out = []
        for l in lines:
            x = json.loads(l)
            td = x['target_doc']
            if (x['status'] == 'intra-dangling' and not changed
                    and td and nums_by_doc.get(td)):
                x['target_article_no'] = nums_by_doc[td][0]
                x['target_exists'] = True
                l = json.dumps(x, ensure_ascii=False) + '\n'
                changed = 1
            out.append(l)
        assert changed, 'seed-C 前置：应存在目标表非空的 intra-dangling 引用'
        write_lines(os.path.join(cp, 'xrefs.jsonl'), out)
        stats = gen_stats(cp)
        caught = stats['faults'].get('S001', 0) < baseline['lean_faults'].get('S001', 0)
        results.append(('seed-C 悬空改指存在条号', 'danglingRef', caught,
                        'S001 %s vs 基线 %s' % (stats['faults'].get('S001'),
                                                baseline['lean_faults'].get('S001'))))

    # ---- seed-D 已解析引用改指另一存在条号 → 阶段五后语料门禁捕获：
    # Lean 参照图计数不变仍漏检，但 check_drug_corpus 第 8 段 raw 可解析
    # 条号集必须包含 target_article_no，改指即红（figureSlip 机械化可查面）。
    with tempfile.TemporaryDirectory() as tmp:
        cp = fresh_corpus(C, tmp)
        changed = 0
        out = []
        for l in read_lines(os.path.join(cp, 'xrefs.jsonl')):
            x = json.loads(l)
            if x['status'] == 'intra-resolved' and changed < 1:
                x['target_article_no'] = '第一条'   # 存在但已非原指
                l = json.dumps(x, ensure_ascii=False) + '\n'
                changed = 1
            out.append(l)
        assert changed, 'seed-D 前置：应存在 intra-resolved 引用'
        write_lines(os.path.join(cp, 'xrefs.jsonl'), out)
        stats = gen_stats(cp)
        lean_caught = (stats['faults'] != baseline['lean_faults']
                       or stats['refs']['total'] != baseline['lean_refs']['total'])
        r = subprocess.run(
            [sys.executable, os.path.join(HERE, 'check_drug_corpus.py'),
             '--corpus', cp, '--figureslip-only'],
            capture_output=True, text=True, timeout=300)
        caught = (not lean_caught) and r.returncode != 0
        results.append(('seed-D 已解析改指异条（figureSlip 机械化捕获）', 'figureSlip',
                        caught, '语料门禁第 8 段 raw 与条号一致检%s（Lean 参照图%s）'
                        % ('红（捕获）' if r.returncode != 0 else '绿（漏检）',
                           '同漏检' if not lean_caught else '红')))

    # ---- 阶段五（item 111）：logic 族四 kind 埋错（纯 Python 通道，不需 lean）
    # 捕获口径：语料副本上跑 check_logic_family.py，对应 kind 发现数 > 基线即捕获。
    logic_stats_base = {}
    lsp = os.path.join(C, 'checks', 'logic-check-stats.json')
    if os.path.exists(lsp):
        logic_stats_base = json.load(open(lsp, encoding='utf-8')).get(
            'by_kind', {})

    def run_logic(corpus_dir):
        # 副本布局与真语料一致：jsonl 在 corpus/ 下、产物在 corpus/checks/ 下
        os.makedirs(os.path.join(corpus_dir, 'checks'), exist_ok=True)
        r = subprocess.run([sys.executable,
                            os.path.join(HERE, 'check_logic_family.py'),
                            '--corpus', corpus_dir, '--fresh', '--quiet'],
                           capture_output=True, text=True, timeout=600)
        assert r.returncode == 0, 'logic 检查跑失败：%s' % r.stderr[:300]
        sp = os.path.join(corpus_dir, 'checks', 'logic-check-stats.json')
        return json.load(open(sp, encoding='utf-8'))

    # seed-L1 造互引环：给一条已解析 intra 引用补反向边 → circular 捕获
    art_lookup, no_by_art = {}, {}
    for a in [json.loads(l) for l in
              read_lines(os.path.join(C, 'articles.jsonl'))]:
        if a.get('article_no'):
            art_lookup.setdefault((a['doc_id'], a['article_no']), a['art_id'])
            no_by_art[a['art_id']] = a['article_no']
    with tempfile.TemporaryDirectory() as tmp:
        cp = fresh_corpus(C, tmp)
        added = 0
        out = []
        for l in read_lines(os.path.join(cp, 'xrefs.jsonl')):
            x = json.loads(l)
            out.append(l)
            if not added and x['status'] == 'intra-resolved' and x.get('target_article_no'):
                # 反向边：目标条的真实 art_id 回指源条（节点命名须与源侧一致）
                t_art = art_lookup.get((x['target_doc'], x['target_article_no']))
                s_no = no_by_art.get(x['source_art'])
                if t_art and s_no and t_art != x['source_art']:
                    rev = {'source_art': t_art, 'doc_id': x['target_doc'],
                           'article_no': no_by_art.get(t_art),
                           'raw': s_no,
                           'target_title': None, 'target_doc': x['source_doc'],
                           'target_article_no': s_no,
                           'status': 'intra-resolved', 'target_exists': True}
                    out.append(json.dumps(rev, ensure_ascii=False) + '\n')
                    added = 1
        assert added, 'seed-L1 前置：应存在 intra-resolved 引用'
        write_lines(os.path.join(cp, 'xrefs.jsonl'), out)
        st = run_logic(cp)
        caught = st.get('by_kind', {}).get('circular', 0) > logic_stats_base.get('circular', 0)
        results.append(('seed-L1 造互引环', 'circular', caught,
                        'circular %s vs 基线 %s' % (st.get('by_kind', {}).get('circular'),
                                                    logic_stats_base.get('circular'))))

    # seed-L2 期限冲突：单条强期限限定符并列两个数值 → contradiction 捕获
    with tempfile.TemporaryDirectory() as tmp:
        cp = fresh_corpus(C, tmp)
        done = 0
        out = []
        for l in read_lines(os.path.join(cp, 'articles.jsonl')):
            a = json.loads(l)
            if not done and re.search(r'(三十|七|十)日内', a['text']):
                a['text'] = a['text'] + '应当在三十日内、十五日内完成核验。'
                l = json.dumps(a, ensure_ascii=False) + '\n'
                done = 1
            out.append(l)
        assert done, 'seed-L2 前置：应存在含强期限限定符的条文'
        write_lines(os.path.join(cp, 'articles.jsonl'), out)
        st = run_logic(cp)
        caught = st.get('by_kind', {}).get('contradiction', 0) > logic_stats_base.get('contradiction', 0)
        results.append(('seed-L2 期限并列冲突', 'contradiction', caught,
                        'contradiction %s vs 基线 %s' % (st.get('by_kind', {}).get('contradiction'),
                                                         logic_stats_base.get('contradiction'))))

    # seed-L3 定义冲突：同一定语两处定义其一改字面 → conflictingDefinition 捕获
    with tempfile.TemporaryDirectory() as tmp:
        cp = fresh_corpus(C, tmp)
        done = 0
        arts = [json.loads(l) for l in read_lines(os.path.join(cp, 'articles.jsonl'))]
        term_hits = {}
        for a in arts:
            m = re.search(r'([\u4e00-\u9fffA-Za-z0-9·]{2,20})[，,]\s*(?:是指|系指)', a['text'])
            if m:
                term_hits.setdefault(m.group(1), []).append(a['art_id'])
        two = next((t for t, ids in term_hits.items() if len(ids) >= 2), None)
        out = []
        if two:
            target_ids = term_hits[two]
            for l in read_lines(os.path.join(cp, 'articles.jsonl')):
                a = json.loads(l)
                if a['art_id'] == target_ids[-1] and not done:
                    # 同一定语追加第三种定义字面 → 冲突簇成立
                    a['text'] = a['text'] + '%s，是指种子第二定义文本完全不同。' % two
                    l = json.dumps(a, ensure_ascii=False) + '\n'
                    done = 1
                out.append(l)
        else:
            # 语料无既有双定义：给两条文各追加同一定语不同定义
            ids = [a['art_id'] for a in arts if re.search(r'是指|系指', a['text'])][:1]
            for a in arts:
                if a['art_id'] == ids[0]:
                    a['text'] += '测试术语，是指定义文本甲。'
                    done += 1
                elif done and '测试术语' not in a['text'] and a['art_index'] < 50:
                    a['text'] += '测试术语，是指定义文本乙完全不同。'
                    done += 1
                    break
                l = json.dumps(a, ensure_ascii=False) + '\n'
                out.append(l)
            else:
                pass
            out = [json.dumps(json.loads(l), ensure_ascii=False) + '\n'
                   for l in out]
        assert done >= 1, 'seed-L3 前置：应能构造双定义'
        write_lines(os.path.join(cp, 'articles.jsonl'), out)
        st = run_logic(cp)
        caught = st.get('by_kind', {}).get('conflictingDefinition', 0) > logic_stats_base.get('conflictingDefinition', 0)
        results.append(('seed-L3 定义字面冲突', 'conflictingDefinition', caught,
                        'conflictingDefinition %s vs 基线 %s' % (
                            st.get('by_kind', {}).get('conflictingDefinition'),
                            logic_stats_base.get('conflictingDefinition'))))

    # seed-L4 gap 指向不存在的实施办法 → gap 捕获
    with tempfile.TemporaryDirectory() as tmp:
        cp = fresh_corpus(C, tmp)
        done = 0
        out = []
        for l in read_lines(os.path.join(cp, 'articles.jsonl')):
            a = json.loads(l)
            if not done and a.get('article_no') and a['art_index'] < 20:
                a['text'] = a['text'] + '具体产品名录由本部门制定、调整并公布。'
                l = json.dumps(a, ensure_ascii=False) + '\n'
                done = 1
            out.append(l)
        write_lines(os.path.join(cp, 'articles.jsonl'), out)
        st = run_logic(cp)
        caught = st.get('by_kind', {}).get('gap', 0) > logic_stats_base.get('gap', 0)
        results.append(('seed-L4 指向缺采实施办法', 'gap', caught,
                        'gap %s vs 基线 %s' % (st.get('by_kind', {}).get('gap'),
                                                logic_stats_base.get('gap'))))

    # NC-5 负控制：未改动语料副本重跑，发现数必须恒等于基线（检查器自稳，无误报漂移）
    with tempfile.TemporaryDirectory() as tmp:
        cp = fresh_corpus(C, tmp)
        st = run_logic(cp)
        same = st.get('findings_total') == json.load(
            open(os.path.join(C, 'checks', 'logic-check-stats.json'),
                 encoding='utf-8')).get('findings_total')
        results.append(('NC-5 未改语料重跑恒等', 'negative', same,
                        'findings_total %s' % st.get('findings_total')))

    # ---- seed-B / NC-4 去后缀 → designationsUnique 定理红（需 lean）
    if lean_tool is None:
        results.append(('seed-B 去后缀', 'duplicateDesignation', None, 'lean 缺失，未跑'))
        results.append(('NC-4 去后缀（负控制）', 'negative', None, 'lean 缺失，未跑'))
    else:
        with tempfile.TemporaryDirectory() as tmp:
            cp = fresh_corpus(C, tmp)
            arts = [l.replace('sj-js-01#A001.2', 'sj-js-01#A099')
                    for l in read_lines(os.path.join(cp, 'articles.jsonl'))]
            write_lines(os.path.join(cp, 'articles.jsonl'), arts)
            r = subprocess.run([sys.executable, os.path.join(HERE, 'gen_lean_corpus.py'),
                                '--corpus', cp], capture_output=True, text=True, timeout=300)
            assert r.returncode == 0, '生成器跑失败：%s' % r.stderr[:300]
            r = subprocess.run([lean_tool, os.path.join('DrugReg', 'SjJs01.lean')],
                               cwd=os.path.join(cp, 'lean'),
                               capture_output=True, text=True, timeout=300)
            out_text = (r.stdout or '') + (r.stderr or '')
            caught = r.returncode != 0 and ('designationsUnique' in out_text
                                            or 'dupManaged' in out_text)
            results.append(('seed-B 去后缀', 'duplicateDesignation', caught,
                            'designationsUnique/dupManaged 定理%s' % ('红（捕获）' if caught else '未红（漏检）')))
            results.append(('NC-4 去后缀（负控制：内核拒绝假声明）', 'negative', caught,
                            '内核拒绝无后缀重复条号' if caught else '未拒绝'))

        # ---- NC-1 / NC-2 / NC-3：在真实模块上内置错误声明，内核必须拒绝
        lean_src_dir = os.path.join(C, 'lean')
        for nc_id, need_int, mutate in [
            ('NC-1 danglingInternal：declared 清单删一条', True, 'drop_fault'),
            ('NC-3 danglingInternal：declared 标签改错', True, 'corrupt_tag'),
            ('NC-2 externalIndex：待采索引删一条', False, 'drop_entry'),
        ]:
            with tempfile.TemporaryDirectory() as tmp:
                os.makedirs(os.path.join(tmp, 'lean'), exist_ok=True)
                shutil.copytree(os.path.join(lean_src_dir, 'DrugReg'),
                                os.path.join(tmp, 'lean', 'DrugReg'))
                fp, kind, m = find_module(lean_src_dir,
                                          need_internal_faults=need_int,
                                          need_external_index=not need_int)
                if fp is None:
                    results.append((nc_id, 'negative', None, '找不到含声明清单的模块'))
                    continue
                src = open(fp, encoding='utf-8').read()
                # 阶段五（item 110）修：删除单条后列表可空（无尾逗号），
                # 旧正则强制要求 `},` 在单条模块上无可改 → 负控制恒绿失效。
                if mutate == 'drop_fault':
                    src = re.sub(r'\{ source := [^\n]*?\},?[ \t]*', '', src, count=1)
                elif mutate == 'corrupt_tag':
                    src = re.sub(r'tag := "[A-Z0-9]+"', 'tag := "X999"', src, count=1)
                else:  # drop_entry
                    src = re.sub(r'\{ title := [^\n]*?\},?[ \t]*', '', src, count=1)
                rel = os.path.relpath(fp, lean_src_dir)
                # 改的是 tmp 里的副本：按同相对路径覆盖
                tmp_fp = os.path.join(tmp, 'lean', 'DrugReg', os.path.basename(fp))
                open(tmp_fp, 'w', encoding='utf-8').write(src)
                r = subprocess.run([lean_tool, rel], cwd=os.path.join(tmp, 'lean'),
                                   capture_output=True, text=True, timeout=300)
                rejected = r.returncode != 0
                results.append((nc_id, 'negative', rejected,
                                '内核%s' % ('拒绝（红）' if rejected else '竟未拒绝——负控制失效')))

    ok = True
    for name, kind, caught, detail in results:
        if caught is None:
            mark = '⚠️'
        elif caught:
            mark = '✅'
        else:
            mark = '❌'
        print('%s  [%s] %s — %s' % (mark, kind, name, detail))
        if caught is False:
            ok = False
    capture = {}
    for name, kind, caught, detail in results:
        if kind in ('danglingRef', 'duplicateDesignation', 'figureSlip',
                    'circular', 'contradiction', 'conflictingDefinition', 'gap'):
            capture.setdefault(kind, []).append(bool(caught))
    report = {
        'capture_rate_by_kind': {
            k: {'caught': sum(v), 'seeds': len(v),
                'rate': round(sum(v) / len(v), 2) if v else None}
            for k, v in capture.items()},
        'negative_controls': [
            {'name': name, 'rejected': bool(caught)}
            for name, kind, caught, _ in results if kind == 'negative'],
        'note': 'figureSlip 机械化可查面（改指一致 + 量纲存在）已入语料门禁第 8 段；'
                '纯语义盲区（raw 与目标自洽但义项非原指）仍需 rules 层，'
                '人工抽样口径见 checks/report-10.md。',
    }
    print(json.dumps(report, ensure_ascii=False, indent=1))
    sys.exit(0 if ok else 1)


if __name__ == '__main__':
    main()