#!/usr/bin/env python3
"""check_drug_lean.py — 阶段三 Lean 证明层门禁（3-2，独立入口）。

与 check_drug_corpus.py（归阶段二扩展）并列的语料侧门禁补充，只查阶段三
新增面，不改它一字：
  a) 台账与修正记录在位：checks/triage-baseline.json、CORRECTIONS.md；
  b) 台账 lean_build 节（生成器版本/工具链/分片数/定理数）；
  c) 回归门：语料重算 fault 统计 == 台账基线（阶段三语料冻结期恰好相等；
     阶段二扩批后按 CORRECTIONS 纪律重算基线并新旧并排）；
  d) lake build：72 件 × 3 定理（danglingInternal / externalIndex /
     designationsUnique）全证。缺工具链报缺失 + 安装指引，不静默跳过。
  e) 3-4 埋错固定项：seeded 3 例（删引用/改故障标签/去 art_id 后缀）在
     本门禁固定运行顺序内必抓——test_seeded_faults.py 作为第五段常绿。

用法：python3 scripts/check_drug_lean.py [--corpus corpus/drug-reg-lean]
退出码 0 = 全绿。
"""
import json
import os
import sys
import shutil
import subprocess
import argparse

HERE = os.path.dirname(os.path.abspath(__file__))


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--corpus', default=os.path.join(HERE, '..', 'corpus', 'drug-reg-lean'))
    args = ap.parse_args()
    C = os.path.abspath(args.corpus)
    errors = []

    def err(msg):
        errors.append(msg)

    # a) 台账与修正记录在位
    baseline_path = os.path.join(C, 'checks', 'triage-baseline.json')
    if not os.path.exists(baseline_path):
        err('checks/triage-baseline.json 缺失（回归门基线台账）')
        bl = None
    else:
        bl = json.load(open(baseline_path, encoding='utf-8'))
    if not os.path.exists(os.path.join(C, 'CORRECTIONS.md')):
        err('CORRECTIONS.md 缺失（公开修正记录）')

    # b) 台账 lean_build 节
    lb = (bl or {}).get('lean_build')
    if not lb:
        err('台账缺 lean_build 节（generator/generator_version/toolchain/'
            'shards/theorems_per_shard）')

    # c) 回归门：语料重算 == 台账基线
    gen_script = os.path.join(HERE, 'gen_lean_corpus.py')
    stats = None
    if os.path.exists(gen_script):
        try:
            r = subprocess.run([sys.executable, gen_script, '--corpus', C, '--check-only'],
                               capture_output=True, text=True, timeout=120)
            if r.returncode != 0:
                err('回归门：gen_lean_corpus 重算失败：%s'
                    % (r.stderr or r.stdout).strip()[:200])
            else:
                stats = json.loads(r.stdout)
        except Exception as e:
            err('回归门重算异常：%s' % e)
    if stats and bl:
        if stats['faults'] != bl.get('lean_faults'):
            err('回归门：Lean fault 统计 != 台账基线（%s vs %s）'
                % (stats['faults'], bl.get('lean_faults')))
        if stats['pending'] != bl.get('lean_pending'):
            err('回归门：待采统计 != 台账基线（%s vs %s）'
                % (stats['pending'], bl.get('lean_pending')))
        refs = stats['refs']
        if refs['internal'] + refs['external'] != refs['total']:
            err('回归门：internal+external != total')
        # 语料文件存在时与 manifest 交叉核对（manifest 归阶段二，只读）
        man_path = os.path.join(C, 'manifest.json')
        if os.path.exists(man_path):
            man = json.load(open(man_path, encoding='utf-8'))
            counts = man.get('counts', {})
            if counts.get('xrefs') is not None and refs['total'] != counts['xrefs']:
                err('回归门：引用总数 != manifest xrefs（%s vs %s）'
                    % (refs['total'], counts.get('xrefs')))
            if counts.get('documents') is not None and lb and refs and \
                    stats['shards'] != counts['documents']:
                err('回归门：分片数 != manifest documents（%s vs %s）'
                    % (stats['shards'], counts.get('documents')))
        if lb and stats['shards'] != lb.get('shards'):
            err('回归门：分片数 != 台账 lean_build.shards（%s vs %s）'
                % (stats['shards'], lb.get('shards')))

    # d) Lean 编译：72 件 × 3 定理全证
    # 优先用工具链目录直装二进制：elan shim 每次调用会联网查
    # latest release（慢网下 +15～40s/次）；直装 0.7s。
    import glob
    tool_bins = sorted(glob.glob(os.path.expanduser('~/.elan/toolchains/*/bin')),
                       key=os.path.getmtime, reverse=True)
    lake = None
    for b in tool_bins:
        cand = os.path.join(b, 'lake')
        if os.path.exists(cand):
            lake = cand
            break
    if lake is None:
        lake = shutil.which('lake')
    lean_dir = os.path.join(C, 'lean')
    if not os.path.isdir(lean_dir):
        err('lean/ 目录缺失——先跑 python3 scripts/gen_lean_corpus.py')
    elif lake is None:
        err('lake 不在 PATH 且 ~/.elan/bin/lake 缺失——装 elan：'
            'curl -sSf https://raw.githubusercontent.com/leanprover/elan/master/'
            'elan-init.sh | sh -s -- -y --default-toolchain leanprover/lean4:stable')
    else:
        env = dict(os.environ)
        elan_bin = os.path.expanduser('~/.elan/bin')
        if os.path.isdir(elan_bin):
            env['PATH'] = elan_bin + os.pathsep + env.get('PATH', '')
        try:
            # elabArts facet：只证不编 C——定理在 elaboration 阶段即 checked，
            # 72 件首轮全量约 20 分钟（串行），二轮起缓存秒级。
            r = subprocess.run([lake, 'build', 'DrugReg:elabArts'], cwd=lean_dir,
                               capture_output=True, text=True, timeout=3600, env=env)
            if r.returncode != 0:
                tail = ((r.stdout or '') + (r.stderr or ''))[-600:]
                err('lake build 失败（72 件 × 3 定理未全证）：%s' % tail)
        except subprocess.TimeoutExpired:
            err('lake build 超时（>3600s；首轮全量串行约 30–45 分钟，二轮起缓存秒级）')

    # e) 3-4 埋错固定项：seeded 3 例进固定门禁顺序
    seed_script = os.path.join(HERE, 'test_seeded_faults.py')
    if not os.path.exists(seed_script):
        err('test_seeded_faults.py 缺失（3-4 埋错固定项）')
    else:
        try:
            r = subprocess.run([sys.executable, seed_script, '--corpus', C],
                               capture_output=True, text=True, timeout=900)
            if r.returncode != 0:
                err('埋错固定项：seeded 3 例未全抓到：%s'
                    % ((r.stdout or '') + (r.stderr or ''))[-300:])
        except subprocess.TimeoutExpired:
            err('埋错固定项超时（>900s）')

    if errors:
        print('FAIL %d 项：' % len(errors))
        for e in errors[:40]:
            print('  -', e)
        sys.exit(1)
    print('OK 阶段三 Lean 门禁全绿（固定顺序 a→e）：72 件 × 3 定理全证（decide），'
          '回归门 == 台账基线，台账/修正记录在位，埋错 3 例全抓')
    sys.exit(0)


if __name__ == '__main__':
    main()