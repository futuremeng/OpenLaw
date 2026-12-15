#!/usr/bin/env python3
"""办事流程 70 件事项级结构化（item 146 第 2 块）。

matters.jsonl：与 70 件「办事指南/流程文件」文档 1:1（每件一条事项记录）。
- 细读 13 件（信息公开指南 12 件 + 申报指南类）逐件成文抽取：事项名称、
  材料清单、时限 4 档（受理/办结/法定/承诺，另加公示期档）、步骤序列、
  依据法条引用（条文级解析照抄既有 xrefs，件级走标题对照）；
- 其余 57 件（公告/通告/公示/方案/列表容器/单行残片）按 逐件定值表 归类：
  结构 三档 structured/partial/unknown，抽不出 的 字段 如实 null 并给
  补救指引（macau 完整性法 / 诚实展示 纪律）。
- 时限档 元素结构 {scope, days|null, date|null, unit, raw, note}：
  非数字 时限（当场答复、受理起始日、窗口截止日）如实记 raw 与 date，
  days 置 null，不硬凑数字。
- 依据法条 引用 只收 法规形态 尾词（法/条例/办法/规定/规范/细则/指南 等）
  的《》引法 与 第X条 组合引法；解析顺序：条文级 xrefs 照抄 → 标题对照 →
  external-named/external。
- 事项级引用 内嵌 matters.jsonl，不动 xrefs.jsonl 恒等式（条文级 6,889 处
  sj 引法已覆盖同一批引文，事项级另立记录属冗余——见 procedural-report.md）。

用法：python3 scripts/build_procedural_matters.py [--corpus ...] [--dry-run]
"""
import json, os, sys, re, hashlib, argparse, collections

HERE = os.path.dirname(os.path.abspath(__file__))
PROC_LEVEL = '办事指南/流程文件'
MATTER_ID_SUFFIX = '#MT01'
ALLOWED_STRUCTURE = {'structured', 'partial', 'unknown'}
ALLOWED_STATUS = {'resolved', 'resolved-alias', 'intra-resolved', 'external',
                  'external-named', 'unresolved-thislaw', 'intra-dangling'}
REVIEWED_BY = 'worker cc012b88（阶段六 dispatch ctx_645d9ea9afdb）'
EXTRACTED_AT = '2026-12-15'

# 纯残留例外件（与 procedural_common 一致）：容器页/检索页，无单一事项。
CONTAINER_UNKNOWN = {
    'sj-bj-12': '首都之窗部门服务列表页（纯残留例外件，原文如实保留）',
    'sj-hn-11': '湖南通知公告各市州局链接页（纯残留例外件，原文如实保留）',
    'sj-sx-13': '山西办事大厅检索页（纯残留例外件，原文如实保留）',
    'sj-sx-14': '山西办事大厅检索页（纯残留例外件，原文如实保留）',
    'sj-ah-11': '安徽省局公示公告栏目列表页（容器页，无单一事项）',
    'sj-gx-12': '广西药品公告通告栏目列表页（容器页，无单一事项）',
    'sj-ha-17': '河南信息公开制度栏目列表页（容器页，无单一事项）',
    'sj-ha-18': '河南公告通告栏目列表页（容器页，无单一事项）',
    'sj-jl-12': '吉林国家标准发布列表页（容器页，无单一事项）',
    'sj-nm-17': '内蒙古公示通告栏目列表页（容器页，无单一事项）',
    'sj-nm-19': '内蒙古法定主动公开内容栏目残片（容器页头部，无事项正文）',
    'sj-xz-13': '西藏医疗器械公告通告栏目列表页（容器页，无单一事项）',
}
# 单行列表入口残片：标题即该公告名，事项名可抽，其余结构无。
FRAGMENT_PARTIAL = {
    'sj-xj-12': '单行列表入口残片（标题与附件名单在位，正文未采）',
    'sj-xj-13': '单行列表入口残片（标题与附件名单在位，正文未采）',
    'sj-xj-14': '单行列表入口残片（标题与发布日期在位，正文未采）',
    'sj-xj-15': '单行列表入口残片（标题与发布日期在位，正文未采）',
    'sj-xj-17': '单行列表入口残片（标题与附件名单在位，正文未采）',
    'sj-xj-19': '单行列表入口残片（标题与发布日期在位，正文未采）',
    'sj-sc-14': '培训课件发布页残片（46 字，标题与发布日期在位）',
    'sj-xz-15': '政府信息公开指南标题残片（36 字，指南本体未采）',
}

# ---- 逐件定值表：细读 13 件 --------------------------------------------
# deadlines 4 档 + 公示期档；每档元素 {scope,days,date,unit,raw,note}。
# steps 步骤短语照录原文；materials 材料行照录原文；basis 由抽取器补。
DETAIL = {
    'sj-bj-13': dict(
        name='北京市药品监督管理局政府信息公开（依申请公开办理）',
        kind='信息公开指南', structure='structured',
        materials=[
            '《北京市政府信息公开申请表》（申请人为公民）',
            '《北京市政府信息公开申请表》（申请人为法人或其他组织）',
        ],
        steps=[
            '提出申请（网上/信函/传真/当面，不受理电话与电子邮箱申请）',
            '登记与保密审查（依照《保守国家秘密法》等对拟公开信息先行审查）',
            '答复（当场答复；不能当场答复的 20 个工作日内，延长 ≤20 个工作日）',
            '权利救济（行政复议或行政诉讼）',
        ],
        deadlines={
            'acceptance': [
                dict(scope='当场答复', days=None, unit=None,
                     raw='能够当场答复的，应当当场予以答复',
                     note='非数字时限，如实记'),
            ],
            'completion': None,
            'statutory': [
                dict(scope='依申请答复', days=20, unit='工作日',
                     raw='自收到申请之日起20个工作日内予以答复',
                     note='延长答复期限最长不得超过20个工作日'),
                dict(scope='主动公开', days=20, unit='工作日',
                     raw='将在该政府信息形成或者变更之日起20个工作日内公开'),
                dict(scope='信息处理费缴纳', days=20, unit='工作日',
                     raw='申请人应当在收到收费通知次日起20个工作日内缴纳费用',
                     note='逾期视为放弃申请'),
            ],
            'promised': None,
            'publicity': None,
        },
    ),
    'sj-cq-12': dict(
        name='重庆市应急管理局政府信息公开（依申请公开办理）',
        kind='信息公开指南', structure='structured',
        materials=['《重庆市应急管理局信息公开申请表》'],
        steps=[
            '提出申请（当面/信函/传真，按《条例》第二十九条书面提出）',
            '登记（收到申请表后予以登记，当面申请出具接收回执）',
            '答复（自收到申请之日起20个工作日内，延长 ≤20 个工作日）',
            '监督保障（投诉举报/行政复议/行政诉讼）',
        ],
        deadlines={
            'acceptance': None,
            'completion': None,
            'statutory': [
                dict(scope='依申请答复', days=20, unit='工作日',
                     raw='自收到申请之日起20个工作日内予以答复',
                     note='延长答复期限最长不超过20个工作日；征求第三方意见时间不计入'),
            ],
            'promised': [
                dict(scope='依申请答复', days=20, unit='工作日',
                     raw='除可以当场答复的外，自收到申请之日起20个工作日内予以答复',
                     note='本机关承诺时限，与法定同源'),
            ],
            'publicity': None,
        },
    ),
    'sj-fj-11': dict(
        name='福建省药品监督管理局政府信息公开（依申请公开办理）',
        kind='信息公开指南', structure='structured',
        materials=['《福建省药品监督管理局政府信息公开申请表》'],
        steps=[
            '1.提出申请（互联网/书面/当场；不直接受理电话申请）',
            '2.申请处理（形式审查，要件不完备 7 个工作日内退回补正）',
            '答复（当场答复；不能当场答复的 20 个工作日内，延长 20 个工作日）',
            '3.不予公开范围 / 4.信息提供形式 / 5.收费',
        ],
        deadlines={
            'acceptance': [
                dict(scope='补正告知', days=7, unit='工作日',
                     raw='对于要件不完备的，自收到申请之日起7个工作日内予以退回，告知申请人做出补正'),
            ],
            'completion': None,
            'statutory': [
                dict(scope='依申请答复', days=20, unit='工作日',
                     raw='自收到申请之日起20个工作日内予以答复',
                     note='特殊情况可延长20个工作日'),
                dict(scope='主动公开', days=20, unit='工作日',
                     raw='自政府信息形成或者变更之日起20个工作日内依法予以公开'),
                dict(scope='执法决定公开', days=7, unit='工作日',
                     raw='行政许可、行政处罚的执法决定信息要在执法决定作出之日起7个工作日内公开',
                     note='法律、行政法规另有规定的除外'),
            ],
            'promised': None,
            'publicity': None,
        },
    ),
    'sj-gd-14': dict(
        name='广东省药品监督管理局政府信息公开（依申请公开办理）',
        kind='信息公开指南', structure='structured',
        materials=[
            '《广东省药品监督管理局政府信息公开申请表》',
            '《广东省药品监督管理局依申请公开流程图》（附件2）',
        ],
        steps=[
            '（二）提出申请（当面/信函/电子邮件）',
            '（三）申请处理：登记初审（描述是否明确、形式要件是否完整、身份证明是否真实）',
            '（五）答复（当场答复；不能当场答复的 20 个工作日内，延长 ≤20 个工作日）',
            '（七）监督保障（投诉举报/行政复议/行政诉讼）',
        ],
        deadlines={
            'acceptance': [
                dict(scope='补正告知', days=7, unit='工作日',
                     raw='自收到申请之日起7个工作日内告知申请人作出补正',
                     note='逾期不补正视为放弃申请'),
            ],
            'completion': None,
            'statutory': [
                dict(scope='依申请答复', days=20, unit='工作日',
                     raw='自申请之日起20个工作日内予以答复',
                     note='延长答复时间不超过20个工作日；征求意见时间不计入'),
            ],
            'promised': None,
            'publicity': None,
        },
    ),
    'sj-ha-16': dict(
        name='河南省药品监督管理局政府信息公开（依申请公开办理）',
        kind='信息公开指南', structure='structured',
        materials=['河南省药品监督管理局政府信息公开申请表'],
        steps=[
            '1．提出申请（在线/邮政寄送/传真/当面；不受理电话与电子邮箱申请）',
            '2．申请的办理和答复（登记、要件审核、7 个工作日内一次性告知补正）',
            '答复（当场答复；不能当场答复的 20 个工作日内，延长 ≤20 个工作日）',
            '3．收费',
        ],
        deadlines={
            'acceptance': [
                dict(scope='补正告知', days=7, unit='工作日',
                     raw='自收到申请之日起7个工作日内一次性告知申请人作出补正',
                     note='答复期限自收到补正申请之日起计算'),
            ],
            'completion': None,
            'statutory': [
                dict(scope='依申请答复', days=20, unit='工作日',
                     raw='自收到申请之日起20个工作日内予以答复',
                     note='延长答复期限最长不得超过20个工作日'),
                dict(scope='主动公开', days=20, unit='工作日',
                     raw='自该政府信息形成或者变更之日起20个工作日内予以公开'),
                dict(scope='行政决定公开', days=7, unit='工作日',
                     raw='行政许可、行政处罚等行政决定应自送达之日起7个工作日内予以公开',
                     note='特殊情形经批准可延长至20个工作日'),
            ],
            'promised': None,
            'publicity': None,
        },
    ),
    'sj-hl-12': dict(
        name='黑龙江省药品监督管理局政府信息公开（依申请公开办理）',
        kind='信息公开指南', structure='structured',
        materials=['《政府信息公开申请表》'],
        steps=[
            '1．提出申请（信函/在线填写申请表）',
            '2．受理申请（登记、要件审核、补正后重新申请）',
            '3．答复（当场答复；不能当场答复的 15 个工作日内，延长 ≤15 个工作日）',
            '4．收费（检索、复制、邮寄等成本费用）',
        ],
        deadlines={
            'acceptance': None,
            'completion': None,
            'statutory': [
                dict(scope='主动公开', days=20, unit='工作日',
                     raw='自政府信息形成或者变更之后起20个工作日内予以公开'),
                dict(scope='依申请答复', days=20, unit='工作日',
                     raw=None,
                     note='条例上限：本文未书明数字，依《条例》（国务院令第711号）'
                          '第二十九条 20 个工作日上限如实记，本文承诺见 promised 档'),
            ],
            'promised': [
                dict(scope='依申请答复', days=15, unit='工作日',
                     raw='自收到申请之日起15个工作日内予以答复',
                     note='本机关自设加严时限，延长 ≤15 个工作日；短于条例20个工作日上限'),
            ],
            'publicity': None,
        },
    ),
    'sj-hn-12': dict(
        name='湖南省药品监督管理局信息公开（依申请公开办理）',
        kind='信息公开指南', structure='structured',
        materials=['《政府信息公开申请表》'],
        steps=[
            '（二）申请提出（填写并提交申请表）',
            '（三）申请方式（当面/信函/传真；不受理电话申请）',
            '（四）申请处理（20 个工作日内答复，延长 ≤20 个工作日；7 个工作日内告知补正）',
            '四、监督方式和程序',
        ],
        deadlines={
            'acceptance': [
                dict(scope='补正告知', days=7, unit='工作日',
                     raw='自收到申请之日起7个工作日内一次性告知申请人作出补正',
                     note='答复期限自收到补正申请之日起计算'),
                dict(scope='征求意见时限（不计入办理期限）', days=15, unit='工作日',
                     raw='最长时限为自收到征求意见书之日起15个工作日'),
            ],
            'completion': None,
            'statutory': [
                dict(scope='依申请答复', days=20, unit='工作日',
                     raw='自收到申请之日起20个工作日内予以答复',
                     note='延长答复期限最长不得超过20个工作日'),
                dict(scope='主动公开', days=20, unit='工作日',
                     raw='自该政府信息形成或者变更之日起20个工作日内予以公开'),
            ],
            'promised': None,
            'publicity': None,
        },
    ),
    'sj-sd-15': dict(
        name='山东省药品监督管理局政府信息公开（依申请公开办理）',
        kind='信息公开指南', structure='structured',
        materials=['《山东省药品监督管理局政府信息公开申请表》'],
        steps=[
            '（一）申请接收渠道（当面/信函/网上）',
            '依申请处理（依《条例》第三十七条区分处理）',
            '4.收费标准（信息处理费）',
        ],
        deadlines={
            'acceptance': None,
            'completion': None,
            'statutory': [
                dict(scope='主动公开', days=20, unit='工作日',
                     raw='自政府信息形成或者变更之日起20个工作日内及时公开'),
                dict(scope='依申请答复', days=None, unit=None, raw=None,
                     note='本文未书明答复期限数字（仅引《条例》），缺失如实记——'
                          '补救：依《条例》第二十九条补齐后复核'),
            ],
            'promised': None,
            'publicity': None,
        },
    ),
    'sj-sn-15': dict(
        name='陕西省药品监督管理局政府信息公开（依申请公开办理）',
        kind='信息公开指南', structure='structured',
        materials=['《政府信息公开申请表》'],
        steps=[
            '（二）申请的提出（现场/下载邮寄/在线/信函电报传真/口头代填）',
            '（三）申请的内容（申请人信息、特征描述、形式要求）',
            '（四）申请的处理（登记、形式审查、7 个工作日内告知补正、20 个工作日内答复）',
            '（五）收费',
        ],
        deadlines={
            'acceptance': [
                dict(scope='正式受理起始', days=None, date='2009-01-01', unit=None,
                     raw='本局自2009年1月1日起正式受理政府信息公开申请'),
                dict(scope='补正告知', days=7, unit='工作日',
                     raw='在收到申请之日起7个工作日内一次性告知申请人作出补正',
                     note='答复期限自收到补正申请之日起计算'),
            ],
            'completion': None,
            'statutory': [
                dict(scope='依申请答复', days=20, unit='工作日',
                     raw='自收到申请之日起20个工作日内予以答复',
                     note='延长答复期限最长不得超过20个工作日'),
                dict(scope='主动公开', days=20, unit='工作日',
                     raw='自政府信息形成或者变更之日起20个工作日内予以公开'),
            ],
            'promised': None,
            'publicity': None,
        },
    ),
    'sj-sx-12': dict(
        name='山西省药品监督管理局政府信息公开（依申请公开办理）',
        kind='信息公开指南', structure='structured',
        materials=[
            '《山西省药品监督管理局政府信息公开申请表》（附件2）',
            '山西省药品监督管理局依申请公开流程图（附件1）',
        ],
        steps=[
            '（二）申请方式：1.填写申请表 → 2.递交申请表（电子邮件/信函/当面）',
            '（三）申请处理（形式审查、要件不完备退回补充、四种答复情形）',
            '（四）办理时限（当场答复；15 个工作日内答复，延长 ≤15 个工作日）',
            '（五）收费',
        ],
        deadlines={
            'acceptance': [
                dict(scope='正式受理起始', days=None, date='2018-11-01', unit=None,
                     raw='本机关自2018 年11月1日起正式受理政府信息公开申请'),
            ],
            'completion': None,
            'statutory': [
                dict(scope='主动公开', days=20, unit='工作日',
                     raw='最晚自信息产生后的20个工作日内予以公开'),
                dict(scope='依申请答复', days=20, unit='工作日',
                     raw=None,
                     note='条例上限：本文未书明数字，依《条例》第二十九条 20 个'
                          '工作日上限如实记，本文承诺见 promised 档'),
            ],
            'promised': [
                dict(scope='依申请答复', days=15, unit='工作日',
                     raw='自收到申请之日起15个工作日内予以答复',
                     note='本机关自设加严时限，延长 ≤15 个工作日'),
            ],
            'publicity': None,
        },
    ),
    'sj-fj-12': dict(
        name='医疗机构因临床急需临时进口少量医疗器械审批',
        kind='申报指南', structure='structured',
        materials=[
            '申请表', '医疗器械相关资料', '医疗器械使用必要性评估资料',
            '医疗器械使用可行性评估资料', '证明性文件', '承诺书',
        ],
        steps=[
            '（一）医疗机构准备申报材料，快递至国家药监局医疗器械注册管理司',
            '（二）国家药监局组织技术审评与论证，以局综合司函形式作决定',
            '（三）医疗机构凭复函通过经营企业一次性申请进口报关',
        ],
        conditions=[
            '申请人应当为符合要求的三级甲等医院（治疗能力、专业科室、专家团队三项要求）',
            '进口医疗器械应为临床急需、国外已上市国内尚无同品种获批的第二类、第三类医疗器械，'
            '不含大型医用设备配置许可管理设备',
        ],
        deadlines={
            'acceptance': None, 'completion': None,
            'statutory': None, 'promised': None, 'publicity': None,
        },
        structure_note='本文无数字办理时限（答复/办结期限未书明），4 档缺失如实记',
    ),
    'sj-gz-17': dict(
        name='贵州省职业化专业化药品检查员实训基地遴选',
        kind='申报公告', structure='structured',
        materials=[
            '《贵州省职业化专业化药品检查员实训基地申报材料清单》（附件1）',
            '《贵州省职业化专业化药品检查员实训基地申报表》（附件2）',
        ],
        steps=[
            '企业（单位）申报 → 材料审核 → 实地考察 → 综合评审 → 公示公告 → 认定挂牌',
        ],
        deadlines={
            'acceptance': [
                dict(scope='材料提交截止', days=None, date='2026-11-16', unit=None,
                     raw='材料提交截止时间为2026年11月16日'),
            ],
            'completion': None, 'statutory': None, 'promised': None, 'publicity': None,
        },
    ),
    'sj-sh-15': dict(
        name='上海市药品不良反应监测哨点确定与管理',
        kind='工作指南（申报类）', structure='structured',
        materials=[
            '哨点医院申请表', '医疗机构等级证书复印件', '自评报告', '其他需要报送的材料',
            '哨点药房申请表', '经营企业营业执照复印件', '自评报告（哨点药房）',
            '其他需要报送的材料（哨点药房）',
        ],
        steps=[
            '1.区监测部门择优形成推荐名单提交市监测中心',
            '2.医疗机构自愿申请提交材料（申请表、等级证书、自评报告等4项）',
            '3.经营企业自愿申请提交材料（申请表、营业执照、自评报告等4项）',
            '4.市监测中心技术审核（必要时专家评审）→ 市药品监管局审核 → 会市卫生健康委发文确定',
            '5.市监测中心负责建设与日常管理；区监测部门推荐与协同管理',
            '6.国家哨点有效期内可直接确定为本市哨点医院',
            '7.有效期届满前60日提出复评申请',
        ],
        deadlines={
            'acceptance': [
                dict(scope='复评申请提前量', days=60, unit='日',
                     raw='有效期届满前60日，监测哨点应当向市监测中心提出复评申请'),
            ],
            'completion': None,
            'statutory': [
                dict(scope='监测哨点有效期', days=5, unit='年',
                     raw='监测哨点有效期为五年'),
                dict(scope='复评周期', days=5, unit='年',
                     raw='每五年对监测哨点进行复评'),
            ],
            'promised': None, 'publicity': None,
        },
    ),
}

# 公示期 30 天两件
PUBLICITY_30D = {
    'sj-sh-16': '公示期自发布之日起30天',
    'sj-sh-23': '公示期自发布之日起30天',
}
# 缴费 5 工作日 + 注册收费环节
GZ16 = dict(
    kind='收费实施细则（公告发布）', structure='partial',
    steps=['行政审批受理（出具受理通知书）', '技术审评环节（补证资料通知书）',
           '注册审批缴费（缴费通知书）'],
    deadlines={
        'acceptance': None, 'completion': None,
        'statutory': [
            dict(scope='注册申请人缴费', days=5, unit='工作日',
                 raw='注册申请人应当自收到《医疗器械注册审批缴费通知书》起5个工作日内'
                     '按照《通知书》要求缴纳费用',
                 note='未在规定期限内缴纳费用的，视为放弃申请'),
        ],
        'promised': None, 'publicity': None,
    },
)
# 培训报名截止
LN14_EXTRA = dict(
    kind='培训通知', structure='partial',
    deadlines={
        'acceptance': [
            dict(scope='报名材料发送截止', days=None, date='2026-01-22', unit=None,
                 raw='于1月22日前发送至邮箱',
                 note='成文日期为2026年1月20日，年份按成文年份推定为2026，如实记'),
        ],
        'completion': None, 'statutory': None, 'promised': None, 'publicity': None,
    },
)
# 通关单 1 个工作日（cq-13 方案承诺）
CQ13_EXTRA = dict(
    kind='工作方案（试行）', structure='partial',
    deadlines={
        'acceptance': None,
        'completion': [
            dict(scope='进口药品通关单出具', days=1, unit='工作日',
                 raw='在1个工作日内出具《进口药品通关单》',
                 note='本市优化办理流程后的承诺时限'),
        ],
        'statutory': None, 'promised': None, 'publicity': None,
    },
)
# 无数字时限的 方案/细则/指南 全文类：4 档如实空
NULL_DEADLINES = {
    'sj-cq-13': CQ13_EXTRA, 'sj-gz-12': dict(kind='行业指南（反垄断）', structure='partial'),
    'sj-gz-16': GZ16, 'sj-hb-14': dict(kind='技术指南发布公告', structure='partial'),
    'sj-hi-18': dict(kind='工作通知', structure='partial'),
    'sj-ln-14': LN14_EXTRA, 'sj-ln-15': dict(kind='监督检查措施公告', structure='partial'),
    'sj-ln-16': dict(kind='整改指南（公告发布）', structure='partial'),
    'sj-nx-11': dict(kind='技术指南（通知印发）', structure='partial'),
    'sj-nx-12': dict(kind='技术指南（通知印发）', structure='partial'),
    'sj-js-16': dict(kind='申报通知（残片）', structure='partial'),
    'sj-sc-21': dict(kind='检查结果通告', structure='partial'),
}
# 监督抽检/质量公告类：模板 partial
ANNOUNCE_PARTIAL = {
    'sj-gd-13': '监督抽检年报通告', 'sj-gs-17': '监督抽检结果通告',
    'sj-gs-18': '监督检查结果通告', 'sj-gs-19': 'GMP符合性检查结果公告',
    'sj-ha-19': '质量监督抽检结果公告', 'sj-he-13': '药品质量公告',
    'sj-he-14': '公告（许可证件发放类）', 'sj-he-15': '通告（征求意见类）',
    'sj-hi-16': '运输贮存服务企业名单公告', 'sj-hi-17': '第三方物流企业名单公告',
    'sj-js-15': '成品检验指南发布通告', 'sj-nm-18': '不符合规定药品信息（附件名单件）',
    'sj-nm-20': '抽检不符合规定药品通告', 'sj-qh-13': '化妆品监督抽检通告',
    'sj-qh-14': '化妆品监督抽检通告', 'sj-qh-15': '药品抽检不符合规定通告',
    'sj-qh-16': '药品抽检不符合规定通告', 'sj-sc-22': '药品不符合规定通告',
    'sj-sh-24': '药品质量抽检通告', 'sj-xz-14': '国家局通告附件名单件',
    'sj-xz-16': '国家医疗器械监督抽检结果通告', 'sj-yn-11': '抽检结果通告（你用我检）',
    'sj-yn-12': '医疗器械质量监督抽检结果通告',
}

# 依据法条尾词（法规形态收录取）
LAW_TAIL = r'(?:法|条例|办法|规定|规范|细则|指南|导则|要求|规则|标准|公告|通告|决定|方案)'
LAW_CITE = re.compile(r'《[^》\n]{2,60}?%s》' % LAW_TAIL)
ART_CITE = re.compile(r'第[%s]+条' % '一二三四五六七八九十百千零〇两')
NORM = lambda s: re.sub(r'[\s\u3000·・—–-]+', '', s or '')


def load(corpus):
    C = corpus
    docs = {}
    for l in open(os.path.join(C, 'documents.jsonl'), encoding='utf-8'):
        d = json.loads(l); docs[d['doc_id']] = d
    arts = collections.defaultdict(list)
    for l in open(os.path.join(C, 'articles.jsonl'), encoding='utf-8'):
        a = json.loads(l); arts[a['doc_id']].append(a)
    xrefs = [json.loads(l) for l in open(os.path.join(C, 'xrefs.jsonl'), encoding='utf-8')]
    return docs, arts, xrefs


def build_xref_index(xrefs, docs):
    """条文级引文解析索引：norm(《法》+条号) 与 norm(法名) → 解析元数据（取众数）。"""
    by_combo, by_title = {}, {}
    title2doc = {}
    for did, d in docs.items():
        t = NORM(d['title'])
        if t:
            title2doc.setdefault(t, did)
    for x in xrefs:
        key_t = NORM(x.get('target_title') or '')
        key_art = x.get('target_article_no')
        if key_t and key_art:
            meta = (x.get('status'), x.get('target_doc'), key_art,
                    x.get('target_exists', False))
            by_combo.setdefault((key_t, key_art), []).append(meta)
        if key_t:
            meta = (x.get('status'), x.get('target_doc'), None,
                    x.get('target_exists', False))
            by_title.setdefault(key_t, []).append(meta)
    def majority(lst):
        return collections.Counter(tuple(m) for m in lst).most_common(1)[0][0]
    return by_combo, {t: majority(m) for t, m in by_title.items()}, title2doc


def extract_alias_map(texts):
    """从 70 件全文收集 以下简称 定义：正式名 → 简称。"""
    alias = {}
    pat = re.compile(r'《([^》\n]{4,40})》[^《\n]{0,60}?以下简称[《"「]([^》"」\n]{2,10})[》"」]')
    for t in texts:
        for full, short in pat.findall(t):
            alias.setdefault(NORM(short), NORM(full))
    return alias


def extract_basis(doc_id, text, by_combo, by_title, title2doc, alias):
    """法规形态引法 + 第X条 → 事项级依据记录（条文级照抄，件级标题对照）。

    解析顺序：简称还原 → 条文级 xrefs 组合解析照抄 → 法名标题对照 →
    语料外名称。按 归一化法名 去重，一条引法只记一次。
    """
    refs, seen_titles, seen_combos = [], set(), set()

    def canon_title(tt):
        """简称还原 + 去 中华人民共和国 前缀对照。"""
        n = NORM(tt)
        return alias.get(n, n)

    def add_combo(tt, an):
        key = (canon_title(tt), an)
        if key in seen_combos:
            return
        seen_combos.add(key)
        seen_titles.add(canon_title(tt))
        hit = by_combo.get(key)
        if hit:
            st, td, ta, ex = majority3(hit)
            refs.append(dict(raw='《%s》%s' % (tt.strip('《》'), an),
                             target_title=tt.strip('《》'), target_doc=td,
                             target_article_no=ta, status=st,
                             resolution='条文级 xrefs 解析照抄'))
        else:
            _append_title_ref(refs, canon_title(tt), by_title, title2doc,
                              raw='《%s》%s' % (tt.strip('《》'), an), an=an)

    def add_title(tt):
        n = canon_title(tt)
        if n in seen_titles:
            return
        seen_titles.add(n)
        _append_title_ref(refs, n, by_title, title2doc,
                          raw='《%s》' % tt.strip('《》'))

    for para in re.split(r'\n{2,}', text):
        if '《' not in para:
            continue
        laws = [m.strip('《》') for m in LAW_CITE.findall(para)]
        arts_n = ART_CITE.findall(para)
        for law in laws:
            for an in arts_n:
                add_combo(law, an)
            if not arts_n:
                add_title(law)
    return refs or None


def _append_title_ref(refs, n, by_title, title2doc, raw, an=None):
    short = n.replace('中华人民共和国', '')
    hit2 = by_title.get(n) or by_title.get(short)
    if hit2:
        st, td, ta, ex = hit2
        refs.append(dict(raw=raw, target_title=n, target_doc=td,
                         target_article_no=an, status=st,
                         resolution='法名条文级 xrefs 解析照抄' if td
                         else '法名条文级解析照抄（语料外目标）'))
    elif short in title2doc:
        refs.append(dict(raw=raw, target_title=short,
                         target_doc=title2doc[short], target_article_no=an,
                         status='resolved-alias', resolution='件级标题对照'))
    else:
        refs.append(dict(raw=raw, target_title=n, target_doc=None,
                         target_article_no=an, status='external-named',
                         resolution='语料外名称'))


def majority3(hit):
    return collections.Counter(hit).most_common(1)[0][0]


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--corpus', default=os.path.join(HERE, '..', 'corpus', 'drug-reg-lean'))
    ap.add_argument('--dry-run', action='store_true')
    args = ap.parse_args()
    C = os.path.abspath(args.corpus)
    docs, arts, xrefs = load(C)
    by_combo, by_title, title2doc = build_xref_index(xrefs, docs)
    texts = {did: '\n'.join(a['text'] for a in sorted(arts[did], key=lambda x: x['order']))
             for did in docs if docs[did].get('level') == PROC_LEVEL}
    alias = extract_alias_map(list(texts.values()))
    proc = sorted(d for d, v in docs.items() if v.get('level') == PROC_LEVEL)
    assert len(proc) == 70, '办事流程件数 %d != 70' % len(proc)

    matters = []
    for did in proc:
        d = docs[did]
        text = '\n'.join(a['text'] for a in sorted(arts[did], key=lambda x: x['order']))
        detail = DETAIL.get(did)
        if detail:
            rec = _from_detail(did, d, text, detail, by_combo, by_title, title2doc, alias)
        elif did in CONTAINER_UNKNOWN:
            rec = _container(did, d, CONTAINER_UNKNOWN[did])
        elif did in FRAGMENT_PARTIAL:
            rec = _fragment(did, d, FRAGMENT_PARTIAL[did], text,
                            by_combo, by_title, title2doc, alias)
        elif did in PUBLICITY_30D:
            rec = _templated(did, d, dict(kind='公示（附公示期）', structure='partial'),
                             text, by_combo, by_title, title2doc, alias,
                             publicity=PUBLICITY_30D[did])
        elif did in NULL_DEADLINES:
            rec = _templated(did, d, NULL_DEADLINES[did], text,
                             by_combo, by_title, title2doc, alias,
                             publicity=PUBLICITY_30D.get(did))
        elif did in ANNOUNCE_PARTIAL:
            rec = _templated(did, d, dict(kind=ANNOUNCE_PARTIAL[did],
                                          structure='partial'), text,
                             by_combo, by_title, title2doc, alias,
                             publicity=PUBLICITY_30D.get(did))
        else:
            raise SystemExit('未归类事项：%s（%s）' % (did, d['title'][:40]))
        matters.append(rec)

    matters.sort(key=lambda r: r['matter_id'])
    # 恒等自检：70 件 1:1、结构档与状态档合法、时限结构合法
    ids = [m['source_doc'] for m in matters]
    assert sorted(ids) == proc and len(set(ids)) == 70
    for m in matters:
        assert m['structure'] in ALLOWED_STRUCTURE, m['matter_id']
        for tier, items in m['deadlines'].items():
            for it in (items or []):
                assert it['unit'] in ('工作日', '日', '天', '年', None), m['matter_id']
                assert it['days'] is None or isinstance(it['days'], int), m['matter_id']
        for r in (m['basis_refs'] or []):
            assert r['status'] in ALLOWED_STATUS, (m['matter_id'], r)
    rows = '\n'.join(json.dumps(m, ensure_ascii=False) for m in matters) + '\n'
    if not args.dry_run:
        open(os.path.join(C, 'matters.jsonl'), 'w', encoding='utf-8').write(rows)
        mf_path = os.path.join(C, 'manifest.json')
        mf = json.load(open(mf_path, encoding='utf-8'))
        raw = rows.encode('utf-8')
        mf['procedural']['matters'] = {
            'file': 'matters.jsonl',
            'scope': '70 件「办事指南/流程文件」文档 1:1 事项记录',
            'records': len(matters),
            'structure_totals': dict(collections.Counter(m['structure'] for m in matters)),
            'sha256': hashlib.sha256(raw).hexdigest(),
            'bytes': len(raw),
            'reviewed_by': REVIEWED_BY,
            'extracted_at': EXTRACTED_AT,
        }
        open(mf_path, 'w', encoding='utf-8').write(
            json.dumps(mf, ensure_ascii=False, indent=1))
    st = collections.Counter(m['structure'] for m in matters)
    n_basis = sum(len(m['basis_refs'] or []) for m in matters)
    n_dl = sum(sum(len(v or []) for v in m['deadlines'].values()) for m in matters)
    print('matters=%d structure=%s basis_refs=%d deadline_items=%d%s'
          % (len(matters), dict(st), n_basis, n_dl, ' [dry-run]' if args.dry_run else ''))
    return matters


def _base(did, d):
    return dict(
        matter_id=did + MATTER_ID_SUFFIX,
        source_doc=did,
        extraction=dict(reviewed_by=REVIEWED_BY, extracted_at=EXTRACTED_AT,
                        method='清洗后全文逐件核读抽取（规则+人工二读）',
                        cleaned=did not in CONTAINER_UNKNOWN),
    )


def _from_detail(did, d, text, det, by_combo, by_title, title2doc, alias):
    rec = _base(did, d)
    rec.update(
        matter_name=det['name'], matter_kind=det['kind'],
        materials=det.get('materials'), conditions=det.get('conditions'),
        deadlines=det['deadlines'], steps=det.get('steps'),
        structure=det['structure'],
        structure_note=det.get('structure_note') or
        '事项级结构完整可抽；缺失档见 deadlines 内逐档如实注记',
    )
    rec['basis_refs'] = extract_basis(did, text, by_combo, by_title, title2doc, alias)
    return rec


def _container(did, d, note):
    rec = _base(did, d)
    rec.update(
        matter_name=d['title'], matter_kind='栏目列表页（容器）',
        materials=None, steps=None,
        deadlines={k: None for k in ('acceptance', 'completion', 'statutory',
                                     'promised', 'publicity')},
        structure='unknown',
        structure_note=note + '；补救：回访 source_url 采集事项正文后重抽',
        # 容器件 basis_refs 不抽：列表行题内的《》名非单一事项依据，宁缺勿滥
        basis_refs=None,
    )
    return rec


def _fragment(did, d, note, text, by_combo, by_title, title2doc, alias):
    rec = _base(did, d)
    rec.update(
        matter_name=d['title'].lstrip('· '), matter_kind='单件公告（入口残片）',
        materials=None, steps=None,
        deadlines={k: None for k in ('acceptance', 'completion', 'statutory',
                                     'promised', 'publicity')},
        structure='partial', structure_note=note + '；补救：采全正文后补抽',
        basis_refs=extract_basis(did, text, by_combo, by_title, title2doc, alias),
    )
    return rec


def _templated(did, d, spec, text, by_combo, by_title, title2doc, alias, publicity=None):
    rec = _base(did, d)
    dl = {k: None for k in ('acceptance', 'completion', 'statutory', 'promised',
                            'publicity')}
    if spec.get('deadlines'):
        dl.update(spec['deadlines'])
    if publicity:
        dl['publicity'] = [dict(scope='公示期', days=30, unit='天', raw=publicity)]
    rec.update(
        matter_name=d['title'].split('\n')[0], matter_kind=spec['kind'],
        materials=None, steps=spec.get('steps'), deadlines=dl,
        structure=spec['structure'],
        structure_note='（一）事项名称可抽自文头；（二）材料/步骤/时限缺失如实记——'
                       '该类为信息公开公告件，无申报办理结构；'
                       '补救：如后续采得附件正文含流程/材料，重抽补缺',
    )
    rec['basis_refs'] = extract_basis(did, text, by_combo, by_title, title2doc, alias)
    return rec


if __name__ == '__main__':
    main()