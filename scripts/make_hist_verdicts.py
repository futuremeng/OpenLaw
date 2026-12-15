#!/usr/bin/env python3
"""修法历史（尾批）二读裁决落盘（item 176）。

复核人＝pi-coding-agent（异上下文：185 条起草为 item 116 会话的脚本模式
+ LLM 判读，本复核人未参与起草；判据沿 154/155 波——首段主导功能，段内
主导序 罚则>定义>义务>许可，权能授予/制度宣示归非规则，授权表述中
许可授予限 发证/经批准 类）。

逐行独立重判 44 行（typing-sample-hist.jsonl 行序键控），4 行 disagree
（均系同文先例可稽：ypstl-2024#A067≡ypstl-2016#A067 罚则、
ypfl-2015#A044≡ypfl-2001#A044 非规则、ypfl-2015#A021≡ypfl-1984#A015
义务、ypstl-2024#A075 处分主导罚则），机器稿类型分歧保留、复核并排在案。

产出：checks/typing-second-read-hist.jsonl（与 H2 同构，行序＝样本行序）
用法：python3 scripts/make_hist_verdicts.py [--corpus corpus/drug-reg-lean]
"""
import json, os, argparse

HERE = os.path.dirname(os.path.abspath(__file__))
DEF_CORPUS = os.path.join(HERE, '..', 'corpus', 'drug-reg-lean')

# disagree 行：rule_id → (reviewer_type, comment)
DISAGREE = {
    'R-ypstl-2024#A067': (
        '罚则',
        '段内含「承担部分或者全部赔偿费用」追偿处置与「依法给予行政处分」'
        '（制裁）信号，按主导序 罚则>义务，主导功能为赔偿追偿与行政处分之'
        '罚则性处置——与 ypstl-2016#A067 同文（155 波裁决：分歧→罚则）；'
        '机器仅据「应当」判义务，未触及主导处置信号。'),
    'R-ypfl-2015#A044': (
        '非规则',
        '「国务院有权限制或者禁止出口」主语为国务院，系权力授予而非对相对人'
        '的行为规范；「禁止」为「有权」的宾语（权能内容），不构成义务信号；'
        '沿同文 ypfl-2001#A044 裁决（154 波：分歧→非规则），ZQ 职权配置'
        '归非规则。'),
    'R-ypfl-2015#A021': (
        '义务',
        '首段「可以出售中药材，国务院另有规定的除外」系授权表述，非发证/'
        '经批准授予类许可标记；主导信号按序落次段「不得出售中药材以外的'
        '药品」之义务，主导序 义务>许可——沿同文 ypfl-1984#A015 裁决'
        '（155 波：分歧→义务）。'),
    'R-ypstl-2024#A075': (
        '罚则',
        '首段主导功能为法律责任章之善意免罚处置：没收假药劣药与违法所得'
        '（财产性处置）并免除其余处罚，罚则性处置主导，按主导序 罚则处置>'
        '「应当」义务表层；机器仅据「应当」判义务，未触及没收/免除主导'
        '信号。'),
}
# agree 行备注（诚实展示：取证锚点等核对细节，可见文字登记）
COMMENT_AGREE = {
    'R-ypsd-2024#A001':
        '决定本文主导功能为修改废止决定本身；机器取证锚在附件1 信号行'
        '（第五十六条修改为…），逐字忠实成立、draft_basis 已如实说明'
        '附件混入——沿 item 116 先例（155 波修正①仅及 H2 七件决定，'
        '本件不随动）。',
}


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--corpus', default=DEF_CORPUS)
    args = ap.parse_args()
    C = os.path.abspath(args.corpus)
    sample = [json.loads(l) for l in open(
        os.path.join(C, 'checks', 'typing-sample-hist.jsonl'),
        encoding='utf-8')]
    out = os.path.join(C, 'checks', 'typing-second-read-hist.jsonl')
    n_dis = 0
    with open(out, 'w', encoding='utf-8') as f:
        for s in sample:
            rid = s['rule_id']
            if rid in DISAGREE:
                rtype, comment = DISAGREE[rid]
                row = {'rule_id': rid, 'verdict': 'disagree',
                       'reviewer_type': rtype, 'excerpt_faithful': True,
                       'basis_sufficient': True, 'comment': comment,
                       'family': s['family']}
                n_dis += 1
            else:
                row = {'rule_id': rid, 'verdict': 'agree',
                       'reviewer_type': None, 'excerpt_faithful': True,
                       'basis_sufficient': True,
                       'comment': COMMENT_AGREE.get(rid),
                       'family': s['family']}
            f.write(json.dumps(row, ensure_ascii=False) + '\n')
    print('二读裁决 %d 行落盘 → checks/typing-second-read-hist.jsonl'
          '（disagree %d）' % (len(sample), n_dis))


if __name__ == '__main__':
    main()