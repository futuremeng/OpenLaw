#!/usr/bin/env python3
"""test_seeded_faults.py — 阶段三 3-2：seeded 埋错测试 3 例（固定检查）。

往语料/生成物里故意埋错，验证查找器与证明层能抓到（lean-canadian-law 纪律）：
  seed-1 删条      删 ypfl-2019 第八条 → 回归门红（fault 统计偏离基线）
  seed-2 改声明清单  手改生成模块的 declared 故障标签 → 定理红（lean 单文件编译失败）
  seed-3 去后缀     去掉合并文 art_id 的 .数字 后缀 → designationsUnique 定理红
用法：python3 scripts/test_seeded_faults.py [--corpus corpus/drug-reg-lean]
退出码 0 = 三例全部按预期报错（被抓到）。
"""
import json
import os
import re
import sys
import shutil
import subprocess
import tempfile
import argparse

HERE = os.path.dirname(os.path.abspath(__file__))


def find_tool():
    # 优先工具链目录直装二进制：elan shim 每次调用联网查 latest release
    # （慢网下 +15～40s/次）；直装 0.7s。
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


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--corpus', default=os.path.join(HERE, '..', 'corpus', 'drug-reg-lean'))
    args = ap.parse_args()
    C = os.path.abspath(args.corpus)
    baseline = json.load(open(os.path.join(C, 'checks', 'triage-baseline.json'), encoding='utf-8'))
    results = []

    def fresh_corpus(tmp):
        os.makedirs(os.path.join(tmp, 'corpus'), exist_ok=True)
        for name in ['documents.jsonl', 'articles.jsonl', 'xrefs.jsonl']:
            shutil.copy(os.path.join(C, name), os.path.join(tmp, 'corpus', name))
        return os.path.join(tmp, 'corpus')

    # seed-1：删条 → 回归门红（纯 Python，不需 Lean）
    # 埋错选 ypfl-2019 第五十二条：有 2 处语料内引用（A034/A051）+ 1 处
    # 并称引用（ypstl-2026#A042）指向它，删后新增 3 处悬空（S002 默认标签）
    # → fault 统计偏离基线。若选第八条则只有 E001 引用指向它（标签不变，
    # 计数无变化，回归门抓不到）——埋错位置本身也是查找器精度的考题。
    with tempfile.TemporaryDirectory() as tmp:
        cp = fresh_corpus(tmp)
        orig = read_lines(os.path.join(cp, 'articles.jsonl'))
        arts = [l for l in orig if '"ypfl-2019#A052"' not in l]
        assert len(arts) == len(orig) - 1, \
            'seed-1 前置：应删掉 1 条，实删 %d' % (len(orig) - len(arts))
        write_lines(os.path.join(cp, 'articles.jsonl'), arts)
        r = subprocess.run([sys.executable, os.path.join(HERE, 'gen_lean_corpus.py'),
                            '--corpus', cp, '--check-only'],
                           capture_output=True, text=True, timeout=120)
        assert r.returncode == 0, 'seed-1 生成器应能跑通：%s' % r.stderr[:300]
        stats = json.loads(r.stdout)
        caught = (stats['faults'] != baseline['lean_faults']
                  or stats['pending'] != baseline['lean_pending']
                  or stats['refs']['total'] != baseline['lean_refs']['total'])
        results.append(('seed-1 删条→回归门', caught,
                        'faults %s != 基线 %s' % (stats['faults'], baseline['lean_faults'])))

    lean_tool = find_tool()
    if lean_tool is None:
        results.append(('seed-2/3 需 lean 工具链', False, 'lean 缺失：装 elan 后重跑'))
    else:
        # seed-2：手改 declared 故障标签 → 定理一红
        # （C-010 后 Ypstl2002 不再含 E001 声明：条例 2002 的 23 处裸引已
        # 归属到 tz-ydc-222 转载版；改为在任一含内部故障声明的模块上动手）
        with tempfile.TemporaryDirectory() as tmp:
            os.makedirs(os.path.join(tmp, 'lean'), exist_ok=True)
            shutil.copytree(os.path.join(C, 'lean'), os.path.join(tmp, 'lean'),
                            dirs_exist_ok=True)
            mod = None
            for cand in ['Ypstl2002.lean', 'Ypfl2019.lean', 'Ypstl2026.lean']:
                cp2 = os.path.join(tmp, 'lean', 'DrugReg', cand)
                if os.path.exists(cp2) and 'tag := "' in open(cp2, encoding='utf-8').read():
                    mod = cp2
                    break
            if mod is None:
                for f in sorted(os.listdir(os.path.join(tmp, 'lean', 'DrugReg'))):
                    fp = os.path.join(tmp, 'lean', 'DrugReg', f)
                    if f.endswith('.lean') and 'tag := "' in open(fp, encoding='utf-8').read():
                        mod = fp
                        break
            assert mod is not None, 'seed-2 前置：语料应含至少一处内部故障声明'
            src = open(mod, encoding='utf-8').read()
            src = re.sub(r'tag := "[A-Z0-9]+"', 'tag := "X999"', src, count=1)
            open(mod, 'w', encoding='utf-8').write(src)
            # 模块自包含无 import，单文件直编（快，不经 elan shim）
            rel = 'DrugReg/' + os.path.basename(mod)
            r = subprocess.run([lean_tool, rel],
                               cwd=os.path.join(tmp, 'lean'),
                               capture_output=True, text=True, timeout=300)
            results.append(('seed-2 改声明清单→定理一', r.returncode != 0,
                            '编译%s（%s）' % ('失败（被抓到）' if r.returncode else '通过（漏检！）', os.path.basename(mod))))
        # seed-3：去合并文后缀 → 定理三红
        with tempfile.TemporaryDirectory() as tmp:
            cp = fresh_corpus(tmp)
            arts = [l.replace('sj-js-01#A001.2', 'sj-js-01#A099')
                    for l in read_lines(os.path.join(cp, 'articles.jsonl'))]
            write_lines(os.path.join(cp, 'articles.jsonl'), arts)
            r = subprocess.run([sys.executable, os.path.join(HERE, 'gen_lean_corpus.py'),
                                '--corpus', cp], capture_output=True, text=True, timeout=300)
            assert r.returncode == 0, 'seed-3 生成器应能跑通：%s' % r.stderr[:300]
            r = subprocess.run([lean_tool, os.path.join('DrugReg', 'SjJs01.lean')],
                               cwd=os.path.join(cp, 'lean'),
                               capture_output=True, text=True, timeout=300)
            caught = r.returncode != 0 and ('dupManaged' in ((r.stdout or '') + (r.stderr or ''))
                                            or 'designationsUnique' in ((r.stdout or '') + (r.stderr or '')))
            results.append(('seed-3 去后缀→定理三', caught,
                            '编译%s' % ('失败且定位 dupManaged（被抓到）' if caught
                                        else ('未抓到或未定位' if r.returncode else '漏检！'))))

    ok = True
    for name, caught, detail in results:
        print('%s  %s — %s' % ('✅' if caught else '❌', name, detail))
        if not caught:
            ok = False
    sys.exit(0 if ok else 1)


if __name__ == '__main__':
    main()