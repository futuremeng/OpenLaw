#!/usr/bin/env python3
"""生成 checks/typing-llm-drafts-h2.jsonl：修法史第二批 24 件 1,204 条中
无信号条文（235 条）与修改决定覆写（5 条）的逐条 LLM 判读表
（item 155，判读者=起草会话，沿 item 95/101/116 同纪律：四规则型逐条
理由、非规则按理由键登记）。

判读口径（沿 A 层 REASONS 与 B 层增补键）：
- 非规则理由键：ML 目的依据 / SY 范围与引致适用 / ZQ 职权配置 /
  ZC 政策宣示倡导 / DX 制度宣示 / WT 授权另行制定 / BZ 激励表彰 /
  SX 施行废止与解释（含修改决定发布）/ JS 技术与程序记载 /
  CK 条款切分残片（item 155 并入 B 层 CK 残片键）；
- 修改决定 7 件沿 ypsd-2024#A001 先例：正文主导功能为决定发布与施行，
  附件改条文混入的 义务/罚则 信号以判读覆写为非规则·SX；
- 条文级判读顺序：首段主导（沿 A 层纪律）。

用法：
  python3 scripts/typing_llm_decisions_hist2.py            # 生成判读表
  python3 scripts/typing_llm_decisions_hist2.py --check    # 只校验覆盖恒等
"""
import json, os, sys

HERE = os.path.dirname(os.path.abspath(__file__))
C = os.path.join(HERE, '..', 'corpus', 'drug-reg-lean')
H2_IDS = (
    'ypfl-1984', 'ypfl-2001', 'ypfl-2013', 'ypfl-dec-2013', 'ypfl-dec-2015',
    'ypstl-2002-1', 'ypstl-2016', 'ypstl-dec-2016', 'ypstl-dec-2019',
    'gzjd-2017', 'ypjyxk-2017', 'hlwy-2017', 'ypsc-2017',
    'ylqxsc-2017', 'ylqxjy-2017', 'ypjyxk-2004', 'hlwy-2004', 'ypsc-2004',
    'ylqxsc-2014', 'ylqxjy-2014', 'ypjg-2003', 'ypgsp-2013',
    'ypjgjd-2012', 'ypgspjd-2016')
DEC_IDS = ('ypfl-dec-2013', 'ypfl-dec-2015', 'ypstl-dec-2016',
           'ypstl-dec-2019', 'gzjd-2017', 'ypjgjd-2012', 'ypgspjd-2016')

# 修改决定 7 件：沿 ypsd-2024#A001 先例覆写为非规则（4 件模式误中
# 罚则/义务系附件改条文混入信号；ypfl-dec-2015 与 ypjgjd-2012 模式
# 本已判非规则，一并登记理由保持台账完整）。
DEC_REASON = 'SX 修改决定发布（附件改条文混入义务/罚则信号，正文主导功能为决定本身与施行日）'
DECISIONS = {}
for d in DEC_IDS:
    DECISIONS['%s#A001' % d] = ('非规则', DEC_REASON)

# 逐件判读表（键=art_id，值=(decision, reason)）。
# 同文体两版（2004/2017、2014/2017）条文同号同文，判读逐条并列不合并。
T = {}


def put(*art_ids, decision, reason):
    for a in art_ids:
        T[a] = (decision, reason)


# —— 法律历史版本 三件（ypfl-1984 / 2001 / 2013）——
put('ypfl-1984#A001', 'ypfl-2001#A001', 'ypfl-2013#A001',
    decision='非规则', reason='ML 制定本法的立法目的与依据条款')
put('ypfl-1984#A002', decision='非规则',
    reason='ZQ 职权配置（国务院卫生行政部门主管全国药品监督管理工作）')
put('ypfl-1984#A003', 'ypfl-2001#A003', 'ypfl-2013#A003',
    decision='非规则', reason='ZC 政策宣示倡导（国家发展现代药和传统药/保护野生药材资源）')
put('ypfl-2001#A004', 'ypfl-2013#A004',
    decision='非规则', reason='ZC 政策宣示倡导（国家鼓励研究和创制新药）')
put('ypfl-2001#A006', 'ypfl-2013#A006',
    decision='非规则', reason='ZQ 职权配置（药品检验机构承担检验工作）')
put('ypfl-1984#A032', decision='非规则',
    reason='WT 授权另行制定（地区性民间习用药材管理办法由国务院卫生行政部门制定）')
put('ypfl-2001#A033', 'ypfl-2013#A033',
    decision='非规则', reason='ZQ 职权配置（组织审评与再评价）')
put('ypfl-1984#A039', 'ypfl-2001#A035', 'ypfl-2013#A035',
    decision='非规则', reason='DX 制度宣示（特殊管理办法实行+授权国务院制定）')
put('ypfl-1984#A040', decision='许可',
    reason='LLM 起草：麻醉药品 只准由指定单位生产供应 系授予形态（GRANT 窄于只准…指定单位）')
put('ypfl-1984#A045', decision='非规则',
    reason='ZQ 职权配置（行使监督职权+设置药政机构）')
put('ypfl-1984#A046', decision='许可',
    reason='LLM 起草：药品监督员 审核发给证书 系发证授予形态')
put('ypfl-1984#A049', decision='非规则',
    reason='ZQ 职权配置（检验机构业务指导关系）')
put('ypfl-1984#A058', decision='定义',
    reason='LLM 起草：本法所说的药品生产 不包括… 系术语外延排除式界定（所称…指 族模式外）')
put('ypfl-1984#A059', decision='非规则',
    reason='WT 授权另行制定（实施办法报准施行+军事主管部门制定）')
put('ypfl-1984#A060', decision='非规则', reason='SX 施行日条款')
put('ypfl-2001#A036', 'ypfl-2013#A036',
    decision='非规则', reason='DX 制度宣示（中药品种保护制度+具体办法授权制定）')
put('ypfl-2001#A037', 'ypfl-2013#A037',
    decision='非规则', reason='DX 制度宣示（处方药与非处方药分类管理制度）')
put('ypfl-2001#A047', 'ypfl-2013#A047',
    decision='非规则', reason='WT 授权另行制定（管理办法由国务院药品监督管理部门会同制定）')
put('ypfl-2001#A063', 'ypfl-2013#A063',
    decision='非规则', reason='SY 竞合引致适用（价格法/广告法补充适用）')
put('ypfl-2001#A089', 'ypfl-2013#A089', decision='罚则',
    reason='LLM 起草：违反价格管理规定 依照价格法处罚 系引致处罚条款')
put('ypfl-2001#A093', 'ypfl-2013#A093', decision='罚则',
    reason='LLM 起草：造成损害 依法承担赔偿责任 系法律责任条款')
put('ypfl-2001#A095', 'ypfl-2013#A095', decision='罚则',
    reason='LLM 起草：责令改正+没收+行政处分 系制裁条款（行政在 给予处分 中间致模式未中）')
put('ypfl-2001#A096', 'ypfl-2013#A096', decision='罚则',
    reason='LLM 起草：责令退还+行政处分+撤销检验资格 系制裁条款')
put('ypfl-2001#A098', 'ypfl-2013#A098', decision='罚则',
    reason='LLM 起草：责令限期改正+改变撤销 系上级监督纠错制裁条款')
put('ypfl-2001#A101', 'ypfl-2013#A101',
    decision='非规则', reason='JS 技术与程序记载（货值金额计算口径）')
put('ypfl-2001#A103', 'ypfl-2013#A103',
    decision='非规则', reason='WT 授权另行制定（中药材管理办法由国务院另行制定）')
put('ypfl-2001#A104', 'ypfl-2013#A104',
    decision='非规则', reason='DX 制度宣示（预防性生物制品流通特殊管理）')
put('ypfl-2001#A105', 'ypfl-2013#A105',
    decision='非规则', reason='WT 授权另行制定（解放军执行办法由国务院/中央军委制定）')
put('ypfl-2001#A106', 'ypfl-2013#A106',
    decision='非规则', reason='SX 施行日条款')

# —— 行政法规历史版本 两件（ypstl-2002-1 / ypstl-2016）——
put('ypstl-2002-1#A001', 'ypstl-2016#A001',
    decision='非规则', reason='ML 制定本条例的依据条款')
put('ypstl-2002-1#A002', 'ypstl-2016#A002',
    decision='非规则', reason='ZQ 职权配置（药品检验机构设置规划）')
put('ypstl-2002-1#A040', 'ypstl-2016#A039',
    decision='非规则', reason='ZC 政策宣示倡导（国家鼓励培育中药材 首段主导）')
put('ypstl-2002-1#A048', decision='非规则',
    reason='DX 制度宣示（药品价格实行政府定价等制度）')
put('ypstl-2002-1#A050', decision='非规则',
    reason='ZQ 职权配置（价格主管部门公布定价）')
put('ypstl-2002-1#A056', 'ypstl-2016#A051',
    decision='非规则', reason='ZQ 职权配置（对研制生产经营使用实施监督检查）')
put('ypstl-2002-1#A062', 'ypstl-2016#A057',
    decision='非规则', reason='JS 技术与程序记载（收费依据与标准制定）')
put('ypstl-2002-1#A077', 'ypstl-2016#A071', decision='罚则',
    reason='LLM 起草：未备案 责令限期改正+停止广告发布 系制裁条款')
put('ypstl-2002-1#A080', 'ypstl-2016#A074', decision='罚则',
    reason='LLM 起草：派出机构有权作出行政处罚 系处罚权条款（作出在 有权…处罚 中间）')
put('ypstl-2002-1#A082', 'ypstl-2016#A076', decision='罚则',
    reason='LLM 起草：没收物品监督处理 系罚则附随处置条款')
put('ypstl-2002-1#A086', 'ypstl-2016#A080',
    decision='非规则', reason='SX 施行日条款')

# —— 互联网药品信息服务管理办法 两版（hlwy-2004 / hlwy-2017）——
put('hlwy-2004#A001', 'hlwy-2017#A001',
    decision='非规则', reason='ML 制定本办法的目的与依据')
put('hlwy-2004#A004', 'hlwy-2017#A004',
    decision='非规则', reason='ZQ 职权配置（网站信息服务监督管理分工）')
put('hlwy-2004#A006', 'hlwy-2017#A006', decision='许可',
    reason='LLM 起草：审核符合条件核发资格证书 系审核发证授予形态')
put('hlwy-2004#A007', 'hlwy-2017#A007',
    decision='非规则', reason='WT 授权另行制定（资格证书格式统一制定）')
put('hlwy-2004#A014', 'hlwy-2017#A014',
    decision='非规则', reason='JS 技术与程序记载（受理决定时限与通知程序）')
put('hlwy-2004#A015', 'hlwy-2017#A015',
    decision='非规则', reason='JS 技术与程序记载（补正告知时限）')
put('hlwy-2004#A020', 'hlwy-2017#A020', decision='许可',
    reason='LLM 起草：变更申请审核决定+同意变更公告 系许可事项变更授予形态')
put('hlwy-2004#A025', 'hlwy-2017#A025', decision='罚则',
    reason='LLM 起草：违法使用证书 依有关法律法规处罚 系引致处罚条款')
put('hlwy-2004#A028', 'hlwy-2017#A028',
    decision='非规则', reason='SX 解释条款')
put('hlwy-2004#A029', 'hlwy-2017#A029',
    decision='非规则', reason='SX 施行与废止条款')

# —— 药品经营许可证管理办法 两版（ypjyxk-2004 / ypjyxk-2017）——
put('ypjyxk-2004#A001', 'ypjyxk-2017#A001',
    decision='非规则', reason='ML 制定本办法的目的与依据')
put('ypjyxk-2004#A002', 'ypjyxk-2017#A002',
    decision='非规则', reason='SY 适用范围条款')
put('ypjyxk-2004#A003', 'ypjyxk-2017#A003',
    decision='非规则', reason='ZQ 职权配置（发证换证变更与日常监督管理分工）')
put('ypjyxk-2004#A006', 'ypjyxk-2017#A006',
    decision='非规则', reason='WT 授权另行制定（验收实施标准制定）')
put('ypjyxk-2004#A007', 'ypjyxk-2017#A007', decision='许可',
    reason='LLM 起草：经营范围核定程序 系许可证载明事项授予行为')
put('ypjyxk-2004#A016', 'ypjyxk-2017#A016', decision='义务',
    reason='LLM 起草：发证机关应暂停受理变更申请 系机关课予（应+暂停 补强，沿 B4 应+动词判法）')
put('ypjyxk-2004#A018', 'ypjyxk-2017#A018', decision='义务',
    reason='LLM 起草：原发证机关应记录/重新核发/收回 系机关课予')
put('ypjyxk-2004#A021', 'ypjyxk-2017#A021',
    decision='非规则', reason='JS 技术与程序记载（监督检查内容列举）')
put('ypjyxk-2004#A023', 'ypjyxk-2017#A023',
    decision='非规则', reason='WT 授权另行制定（现场检查标准由发证机关制定报备）')
put('ypjyxk-2004#A024', 'ypjyxk-2017#A024', decision='罚则',
    reason='LLM 起草：责令限期整改+按规定处理 系违法补救制裁条款')
put('ypjyxk-2004#A027', 'ypjyxk-2017#A027',
    decision='非规则', reason='JS 技术与程序记载（正副本效力）')
put('ypjyxk-2004#A028', 'ypjyxk-2017#A028', decision='义务',
    reason='LLM 起草：发证机关应建立工作档案/报送/建档保存 系机关课予')
put('ypjyxk-2004#A029', 'ypjyxk-2017#A029', decision='义务',
    reason='LLM 起草：企业遗失应立即报告并登载声明 首段企业课予主导')
put('ypjyxk-2004#A031', 'ypjyxk-2017#A031', decision='义务',
    reason='LLM 起草：正本应置于醒目位置 系企业置证课予')
put('ypjyxk-2004#A033', 'ypjyxk-2017#A033',
    decision='非规则', reason='JS 技术与程序记载（许可证统一印制）')
put('ypjyxk-2017#A034', decision='非规则',
    reason='JS 技术与程序记载（电子证书同等法律效力）')
put('ypjyxk-2017#A035', decision='非规则', reason='SX 施行日条款')
put('ypjyxk-2004#A034', decision='非规则', reason='SX 施行日条款')

# —— 药品进口管理办法（ypjg-2003）——
put('ypjg-2003#A001', decision='非规则',
    reason='ML 制定本办法的目的与依据')
put('ypjg-2003#A002', decision='非规则', reason='SY 适用范围条款')
put('ypjg-2003#A006', decision='许可',
    reason='LLM 起草：持通关单/准许证 海关凭单报关验放 系凭证准许授予形态')
put('ypjg-2003#A007', decision='非规则',
    reason='WT 授权制定（进口药品目录制定修订公布）')
put('ypjg-2003#A008', decision='非规则',
    reason='ZQ 职权配置（口岸局进口备案职责列举）')
put('ypjg-2003#A014', decision='非规则',
    reason='JS 技术与程序记载（报验审查程序）')
put('ypjg-2003#A020', decision='非规则',
    reason='ZQ 职权配置（口岸药检所职责列举）')
put('ypjg-2003#A021', decision='非规则',
    reason='ZQ 职权配置（检定所指导协调与标定职责）')
put('ypjg-2003#A033', decision='罚则',
    reason='LLM 起草：按规定予以处理 系兜底处理条款（沿 A 依法处理 罚则键）')
put('ypjg-2003#A036', decision='罚则',
    reason='LLM 起草：批评通报批评+停止资格 系制裁条款（停止…资格 模式外）')
put('ypjg-2003#A037', decision='罚则',
    reason='LLM 起草：海关按规定处理 系引致处罚条款')
put('ypjg-2003#A041', decision='非规则',
    reason='WT 授权另行制定（药材进口备案和口岸检验规定另行制定）')
put('ypjg-2003#A042', decision='许可',
    reason='LLM 起草：凭注册证办理进口准许证 系凭证授予形态')
put('ypjg-2003#A044', decision='非规则', reason='SX 解释条款')
put('ypjg-2003#A045', decision='非规则', reason='SX 施行与废止条款')

# —— 药品生产监督管理办法 两版（ypsc-2004 / ypsc-2017）——
put('ypsc-2004#A001', 'ypsc-2017#A001',
    decision='非规则', reason='ML 制定本办法的目的与依据')
put('ypsc-2004#A003', 'ypsc-2017#A003',
    decision='非规则', reason='ZQ 职权配置（药品生产监督管理分工）')
put('ypsc-2004#A006', 'ypsc-2017#A006',
    decision='非规则', reason='SY 引致适用（分立企业按第四/五条规定办理许可证）')
put('ypsc-2004#A013', 'ypsc-2017#A013',
    decision='非规则', reason='JS 技术与程序记载（正副本效力与印制）')
put('ypsc-2004#A020', 'ypsc-2017#A020', decision='许可',
    reason='LLM 起草：终止生产缴销许可证 系许可注销形态（缴销 模式外）')
put('ypsc-2004#A029', decision='非规则',
    reason='ZQ 职权配置（委托生产受理审批分工）')
put('ypsc-2004#A030', 'ypsc-2017#A029', decision='许可',
    reason='LLM 起草：委托生产申请提交材料受理 系行政许可程序')
put('ypsc-2004#A034', 'ypsc-2017#A033',
    decision='非规则', reason='JS 技术与程序记载（委托生产申请材料项目列举）')
put('ypsc-2004#A010.2', 'ypsc-2017#A010.2',
    decision='非规则', reason='CK 条款切分残片（至第十二条的有关规定 引致残句）')
put('ypsc-2004#A040', 'ypsc-2017#A039',
    decision='非规则', reason='JS 技术与程序记载（监督检查内容列举）')
put('ypsc-2004#A057', 'ypsc-2017#A056', decision='罚则',
    reason='LLM 起草：部门违法发给证书 按规定处理 系机关追责条款')
put('ypsc-2004#A058', 'ypsc-2017#A057', decision='罚则',
    reason='LLM 起草：实施行政许可违法 按有关法律法规处理 系兜底追责条款')
put('ypsc-2004#A059', 'ypsc-2017#A058',
    decision='非规则', reason='SX 解释条款')
put('ypsc-2004#A060', decision='非规则', reason='SX 施行与废止条款')
put('ypsc-2017#A059', decision='非规则',
    reason='JS 技术与程序记载（电子证书同等法律效力）')
put('ypsc-2017#A060', decision='非规则', reason='SX 施行与废止条款')

# —— 医疗器械生产监督管理办法 两版（ylqxsc-2014 / ylqxsc-2017）——
put('ylqxsc-2014#A001', 'ylqxsc-2017#A001',
    decision='非规则', reason='ML 制定本办法的目的与依据')
put('ylqxsc-2014#A003', 'ylqxsc-2017#A003',
    decision='非规则', reason='ZQ 职权配置（生产监督管理分工）')
put('ylqxsc-2014#A004', 'ylqxsc-2017#A004',
    decision='非规则', reason='ZQ 职权配置（制定质量管理规范并监督实施）')
put('ylqxsc-2014#A005', 'ylqxsc-2017#A005',
    decision='非规则', reason='ZQ 职权配置（许可备案信息公开职责）')
put('ylqxsc-2014#A013', 'ylqxsc-2017#A013',
    decision='非规则', reason='JS 技术与程序记载（许可证载明事项记载）')
put('ylqxsc-2014#A020', 'ylqxsc-2017#A020',
    decision='非规则', reason='JS 技术与程序记载（变更补发延续编号期限记载）')
put('ylqxsc-2014#A036', 'ylqxsc-2017#A036', decision='义务',
    reason='LLM 起草：委托方只能委托一家生产 系数量限制课予（只能 模式外）')
put('ylqxsc-2014#A048', 'ylqxsc-2017#A048',
    decision='非规则', reason='ZC 政策宣示倡导（鼓励采用先进技术建立信息化系统）')
put('ylqxsc-2014#A050', 'ylqxsc-2017#A050',
    decision='非规则', reason='DX 制度宣示（分类分级管理）')
put('ylqxsc-2014#A055', 'ylqxsc-2017#A055',
    decision='非规则', reason='ZQ 职权配置（飞行检查职权）')
put('ylqxsc-2014#A061', 'ylqxsc-2017#A061', decision='罚则',
    reason='LLM 起草：按条例第六十三条规定处罚 系引致处罚条款')
put('ylqxsc-2014#A063', 'ylqxsc-2017#A063', decision='罚则',
    reason='LLM 起草：虚假资料取得许可证按规定处罚 系引致处罚条款')
put('ylqxsc-2014#A064', 'ylqxsc-2017#A064', decision='罚则',
    reason='LLM 起草：未备案/虚假资料按规定处罚 系引致处罚条款')
put('ylqxsc-2014#A066', 'ylqxsc-2017#A066', decision='罚则',
    reason='LLM 起草：按条例第六十六条规定处罚 系引致处罚条款')
put('ylqxsc-2014#A067', 'ylqxsc-2017#A067', decision='罚则',
    reason='LLM 起草：条件变化未整改按规定处罚 系引致处罚条款')
put('ylqxsc-2014#A068', 'ylqxsc-2017#A068', decision='罚则',
    reason='LLM 起草：未提交自查报告按规定处罚 系引致处罚条款')
put('ylqxsc-2014#A071', 'ylqxsc-2017#A071',
    decision='非规则', reason='JS 技术与程序记载（格式制定印制与编号编排）')
put('ylqxsc-2017#A072', decision='非规则',
    reason='JS 技术与程序记载（电子证书同等法律效力）')
put('ylqxsc-2014#A072', 'ylqxsc-2017#A073',
    decision='非规则', reason='SX 施行与废止条款')

# —— 医疗器械经营监督管理办法 两版（ylqxjy-2014 / ylqxjy-2017）——
put('ylqxjy-2014#A001', 'ylqxjy-2017#A001',
    decision='非规则', reason='ML 制定本办法的目的与依据')
put('ylqxjy-2014#A003', 'ylqxjy-2017#A003',
    decision='非规则', reason='ZQ 职权配置（经营监督管理分工）')
put('ylqxjy-2014#A004', 'ylqxjy-2017#A004',
    decision='非规则', reason='DX 制度宣示（按风险程度分类管理 首段主导）')
put('ylqxjy-2014#A005', 'ylqxjy-2017#A005',
    decision='非规则', reason='ZQ 职权配置（制定质量管理规范并监督实施）')
put('ylqxjy-2014#A006', 'ylqxjy-2017#A006',
    decision='非规则', reason='ZQ 职权配置（许可备案信息公开职责）')
put('ylqxjy-2014#A050', 'ylqxjy-2017#A050',
    decision='非规则', reason='ZQ 职权配置（飞行检查职权）')
put('ylqxjy-2014#A063', 'ylqxjy-2017#A063',
    decision='非规则', reason='WT 授权另行制定（互联网经营管理规定另行制定）')
put('ylqxjy-2014#A064', 'ylqxjy-2017#A064',
    decision='非规则', reason='JS 技术与程序记载（格式制定印制与编号编排）')
put('ylqxjy-2014#A065', 'ylqxjy-2017#A065', decision='许可',
    reason='LLM 起草：经营范围按分类目录核定 系许可证载明事项核定授予')
put('ylqxjy-2017#A066', decision='非规则',
    reason='JS 技术与程序记载（电子证书同等法律效力）')
put('ylqxjy-2014#A066', 'ylqxjy-2017#A067',
    decision='非规则', reason='SX 施行与废止条款')

# —— 药品经营质量管理规范（ypgsp-2013）——
put('ypgsp-2013#A001', decision='非规则',
    reason='ML 制定本规范的目的与依据')
put('ypgsp-2013#A014', 'ypgsp-2013#A125', decision='义务',
    reason='LLM 起草：企业负责人全面负责/确保… 系质量职责课予')
put('ypgsp-2013#A069', decision='许可',
    reason='LLM 起草：特殊情况企业可采用直调方式购销 系授予形态')
put('ypgsp-2013#A183', decision='非规则',
    reason='WT 授权另行制定（具体要求以附录方式另行制定）')
put('ypgsp-2013#A185', decision='非规则',
    reason='WT 授权另行制定（医疗机构药房/互联网销售规定另行制定）')
put('ypgsp-2013#A187', decision='非规则', reason='SX 施行条款')

DECISIONS.update(T)


def dec_excerpt(text):
    """修改决定 7 件的取证片段：正文发布/施行行起 160 字（逐字子串）。
    二读第一轮：机器稿对覆写行按附件混入信号定位取证（附件改条文行），
    未落在主导功能（SX 决定发布与施行）所在行——此函数把取证锚回正文。"""
    for marker in ('现予公布', '自公布之日起施行', '同时废止', '施行'):
        i = text.find(marker)
        if i >= 0:
            start = text.rfind('\n', 0, i) + 1
            seg = text[start:start + 160]
            if len(text) > start + 160:
                seg = seg.rstrip()
            return seg
    return text[:160]


def main():
    check = '--check' in sys.argv
    arts = {}
    for l in open(os.path.join(C, 'articles.jsonl'), encoding='utf-8'):
        a = json.loads(l)
        if a['doc_id'] in H2_IDS:
            arts[a['art_id']] = a
    # 恒等校验：判读表 art_id 全部实在且落在 24 件内、类型合法
    bad = [k for k in DECISIONS if k not in arts]
    if bad:
        print('FAIL：判读表越界 %d 条：%s' % (len(bad), bad[:5]))
        sys.exit(1)
    import importlib.util
    spec = importlib.util.spec_from_file_location(
        'tp', os.path.join(HERE, 'typing_phase4_rules.py'))
    tp = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(tp)
    need, over = set(), set()
    for aid, a in arts.items():
        typ, _, _ = tp.adjudicate(a)
        if typ == '非规则':
            need.add(aid)
        elif a['doc_id'] in DEC_IDS:
            over.add(aid)
    miss = (need | over) - set(DECISIONS)
    extra = set(DECISIONS) - (need | over)
    if miss:
        print('FAIL：缺判读 %d 条：%s' % (len(miss), sorted(miss)[:5]))
        sys.exit(1)
    if extra:
        print('FAIL：多余判读 %d 条：%s' % (len(extra), sorted(extra)[:5]))
        sys.exit(1)
    for aid, (dec, reason) in DECISIONS.items():
        assert dec in ('义务', '许可', '定义', '罚则', '非规则'), aid
        assert reason, aid
    if check:
        print('OK 判读表恒等：%d 条（无信号 %d + 决定覆写 %d）'
              % (len(DECISIONS), len(need), len(over)))
        return
    out = os.path.join(C, 'checks', 'typing-llm-drafts-h2.jsonl')
    with open(out, 'w', encoding='utf-8') as f:
        for aid in sorted(DECISIONS):
            dec, reason = DECISIONS[aid]
            row = {'art_id': aid, 'decision': dec, 'reason': reason}
            if aid.split('#')[0] in DEC_IDS:  # 修改决定 7 件取证锚回正文
                row['excerpt'] = dec_excerpt(arts[aid]['text'])
            f.write(json.dumps(row, ensure_ascii=False) + '\n')
    import collections
    cnt = collections.Counter(d for d, _ in DECISIONS.values())
    print('判读表 H2 → %s（%d 条：%s）' % (out, len(DECISIONS), dict(cnt)))


if __name__ == '__main__':
    main()
