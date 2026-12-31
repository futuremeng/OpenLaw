# 更新日志

本项目遵循 Semantic Versioning：主版本=数据模型或 SDK 接口不兼容变更（必须附迁移脚本，迁移前自动备份）；次版本=新增能力；修订版本=修复。详见 docs/release-process.md。

## Unreleased

- fix(us): 584 续裁落地——4 通告照录转机器确认、13523 别名判据写死；
  13494 依拍板仍挂账（协调人续裁②④＋拍板追记 2027-01-01）。
  ① 4 份无签署日布告（9198/9215/9216/9527）改刊期日照录不标推断，
  订正复跑销标重建后转机器确认（刊期日＝公布日有官方刊载实据，不算
  推断；四判据齐；若原文明示别的生效日与刊期日冲突则保 pending 逐件
  记因——四件所引皆为首刊签署日/刊期日，不同角色，无冲突）；② 13523
  保别名不另立法（误印号、与 15323 同文、来源同一份 EXECORD），判据进
  代码注释与恒等表；③ 13494（首刊签署本，标识行无签署日且正文无可引
  首刊刊期日）依拍板挂账 skip_no_date 定档 EO 通道——方案①拍板原文明说，
  不硬判；续裁③ 刊期日回退入库不取，如实记；引文检查前置订正保留
  （首刊签署本不误挂版本链）；④ 节级拆分护栏认放宽形态全文件
  （13494/13739 不再误报 failed）。恒等表写死一处：27＝14＋9＋4，4 变体
  含 13523 别名子项与 13494×2（两 EXECORD 归一挂账）；与 546 棒的
  1,327＝1,300 库内＋27 未成令口径明确区分。实库：4 通告照录确认，
  13494 挂账无文书，EO 通道 1,299 令。回归例 TestRunFRPresArchive 钉住。
- fix(us): 节级拆分度量重计重叠订正（584 搭棒，546 挂账 14 条）——
  `articles_after` 旧口径按令逐份累加，同号重刊第二份（13719/14388）
  走 SkipAlreadySplit 时把签署本条数 6+8=14 重复计入，度量 8,885 而
  实库 8,937。订正：实跑终态一律实库实取（`us_fr_eo%` 全量条文，含
  序言/保持全文/重刊第二份，与四桶对账恒等一致）；干跑按 law_id 去重
  估算。回归例 TestRunFROSectionSplitArticlesMetric 钉住（同号重刊
  双份离线镜像，度量==实库且复跑不漂）。新旧对照 8,885 → 8,937。
- feat(us): FR 总统文书 27 份归档执行（item 584，分支 item-584-fr-presdoc-archive，
  主人拍板方案①＝§7.3 四案并取）：① 14 份有编号非 EO（1 军令+6 通告+
  7 总统决定）归「总统文书」档——独立通道 us-govinfo-fr-presdocs 入
  通道登记册；9 份无编号（2 封缜+3 CFIUS+2 指定+1 通知+1 决定）按
  公布日＋该期序位定位入库，显式打标不造文号；4 份真 EO 标识行归
  EO 通道——13739 标识行放宽解析入库（派生形态 fr-us-ident-relaxed，
  日期尾锚定编号后，尾文日期不误读）、13494 挂账定档、13516/13523
  更正件版本链入账（13523 首刊误印 15323 入库，更正件挂 15323 法下
  并登记别名 13523，出处＝更正件正文）。恒等 27＝14＋9＋4 逐份恰一态
  闭合（报告 OpenLawData/reports/fr-presdoc-archive-20270101.json）。②
  文书类型分层落 schema/登记册：dict_doc_form 加法登记 US-MO/US-PROCL/
  US-PDET/US-NDOC（词表种子幂等，无结构迁移）；EO 层存量回填 US-EO；
  fr 通道登记派生形态 fr-us-ident-relaxed。③ 诚实账：4 份无签署日布告
  （9198/9215/9216/9527）首跑以刊期日承载标推断转人工，续裁④/拍板追记
  改刊期日照录确认（刊即生效，不标推断）；其余 19 份
  签署日照录可机器确认；13494 签署日解不出挂账不猜。④ runner
  ingest.RunFRPresArchive（CLI openlaw-us -ingest-fr-presdocs，默认离线
  读年度 zip 留证，-dry-run 试采，复跑幂等）；回归例
  TestRunFRPresArchive/TestClassifyFRPresIdent27 钉住分层与恒等。
8df8760 (fix(us): 节级拆分度量重计重叠订正——articles_after 实跑改实库实取口径（584 搭棒，546 挂账 14 条）)

- feat(us): P3 行政命令节级拆分 + USCODE 官方旁路实核（分支
  p3-child-worktree）：① 拆分层 parse.SplitFREOSections（同 FR 解析器
  派生粒度，版本 +fr-us-sec 入 autoconfirm 通道谱系登记不弱化判据③；
  严格递增节号门控 fail-closed；VerifyIdentity 逐件拼接恒等门控）；
  重建 runner ingest.RunFROSectionSplit（CLI openlaw-us -eo-split；同
  源离线 zip、同 law_id/版本链/留证切片，dropSameDayDoc 后同版本链
  重导，pending 回落机器确认复跑）；实跑 1,300 = 1,234 重建 + 64 不可
  拆保持全文 + 2 同号重刊第二份 SkipAlreadySplit（挂账三例 13526 更正
  件保持全文、13719/14388 重刊件由 P4 版本链接管）；行政命令条文
  1,297 全文 → 8,937 条实库四桶恒等（①重建 8,871=节 7,637+序言
  1,234 ②保持全文 63 ③重刊第二份 3；实跑度量 8,885 含 14 条重计
  重叠，对账 OpenLawData/reports/eo-article-count-reconciliation-
  20261231.md）。
  ② 事故修复两例（诚实保留）：dropSameDayDoc 早期未断 review_log/
  agent_review 的 document 外键（已确认文档均有复核记录行）致 775 法
  条文已清而重导未成——补断引用（import_log/relation 置 NULL 留痕，
  review_log/agent_review 随旧形态清除，新形态重确认另行入册）；
  与 P4 版本链批并发写入的 14075 锁冲突半态与 14388 序 1 区间重叠——
  frSplitOne 修复路径（半态/丢行可修、同号重刊链闭合：失效日=重刊刊
  期日、序 1、AllowParallel）。回归例 TestRunFROSectionSplitConfirmedDoc
  钉住两例。③ USCODE 官方旁路（uscode.house.gov releasepoint 目录
  108,778,152 B 全量 USLM 1.0.15，留证+sha256 在案；逐条探测记录
  reports/uscode-channel-probe-20261231.json）；抽样核对脚本
  scripts/uscode_sampling_check.py（seed 20261231、33 法 41 title、92 对，
  逐法进度+增量落盘可续读）；分型演化 v1→v5（45 文本差 → 6：抽取缺陷/
  修正指令口径差/聚合引用分型后真文本差抽样内 0 例）；10 例人工判定
  与注记 23 分型落盘 reports/uscode-sampling-classification-evolution-
  20261231.md。④ 挂账 27 份非 EO 总统文书实核 + 四方案（docs/sources-us.md
  §7.3，待拍板）；EO 同号重刊版本链方案（三）甲案由 P4 落地。

- feat(us): P4 版本链落地（分支 p4-federated-tail-cleanup，主人 559 拍板
  选②建版本链）：① schema v25→v26 加法式——law_version 加
  `version_seq INTEGER`（NULL=未编序，仅版本链内法编 1..n）+ 索引
  `idx_version_law_seq(law_id, version_seq)`；生效区间沿用既有
  effective_date/expire_date 左闭右开（NULL=至现行），version_no 唯一
  约束不动；存量 1,102 法/51,016 条/1,297 令零扰动（迁移测试
  TestMigrateV25ToV26：列存在、存量行 NULL、计数与区间恒等、编序可写
  可查、幂等重开）；② 检索侧暴露——LawVersions/LawVersionDetail 时间线
  带 version_seq（0=未编序如实不伪装），前端 seq-badge 仅编序法显示；
  ③ COMPS 15 定档包按版本链入账（compsversion.go：修订链=SSA 六卷链式
  闭合序 2–7 末卷至现行；并行篇=分篇/孪生异卷序 2 至现行区间重叠放行；
  真重复 18092 销账保持不进链；快照日依据①在库解出②processedDate 照
  录标注）+ 干跑 13661 误伤修正（已入库本包先判 skip_dup_db 再撞号）；
  ④ EO 同号重刊 3 例（13526/13719/14388）版本链入账（frversion.go：刊
  期日异+签署日同→重刊同文，序 1 闭合于重刊刊期日、序 2 生效=重刊日
  至现行，doc_id `_r2`，判据照录 provenance）；新增测试 5 个（修订链/
  并行篇/真重复/干跑判据/EO 重刊）；干跑逐包处置清单落盘
  docs/reports/comps-versionchain-dryrun-2026-12-31.md。恒等式复算：
  COMPS 1,102 法与 EO 1,297 令件数不许漂。

- feat(us): P4 联邦侧小尾巴清零（分支 p4-federated-tail-cleanup，主人
  2026-01-11 批「要」第四档）：① PPP 8 卷通道落地——Public Papers of the
  Presidents 2009–2016 八年度卷采证齐（RunPPPEvidenceYears 直取专用
  runner，21,950,521 字节零失败）；一总统文书一法（同 FR「一令一法」
  口径）：parse/ppp.go 逐册 item-head/item-date 解析（跨页码标记容忍，
  附录类无日期如实不猜）+ ingest/pppimport.go 离线入库（全文即一节
  显式打标，文书原文字节切片归档 xml/ 层，幂等 skip_dup_db）；实入
  5,664 法（另 111 附录/索引类无日期如实上报），机器确认走例外条款
  （autoconfirm 登记 us-govinfo-ppp 通道）；② COMPS 挂账 24 包逐包实核
  销账/定档：8 法销账入库（无节构 7 包透传兜底全文 + 77777777 包内
  脚注 4 处一致 1944-07-01 替代制定日）、17683 导文壳入库 pending（正文
  源缺挂账）、18092 真重复销账（与 10429 字节差仅 fileId/processedDate
  两行）、15 包同号异文本定档（9 法，留证在案不造第二版本）；恒等式
  1,118 = 1,102 法 + 1 真重复 + 15 定档；联邦法律 1,094→1,102 / 条文
  49,744→51,016；9543 复测仍 404 定档服务器缺件；③ schema v24→v25
  加法扩「总统文书」一级（法域推导 → US，nationalEffectLevels 护栏，
  十二步重建，存量 1,102 法零扰动）；新增测试 9 个（PPP 解析 3、透传
  与替代日 4、PPP 入库 1、v25 迁移 1）；门禁全绿。数据仓只推 gitea，
  代码仓双远端，不合 main 等放行。

- fix(checks): 472 断点残数对账收口（分支 496-breakpoint-residual-reconcile，
  247 波挂账 沿 151 先例 挂到 语料扩量波 销项）：现态 fresh 复跑 321 件
  字节恒等 自稳，704 在案 逐件 三态 对账——已闭合 461 + 失配 11 + 真残数 0
  = 472（保守端 报数，δ 区间 如实）；390 自引观察 行 全数 已闭合（断点暂存
  快照 伪影，现态 151 引用 实核 无 自环）；82 件 CONF 残数位 现态 258 件
  全量 实核 247 再现 + 11 文本漂移 续记 不硬裁；真残数 0 → 另册 待二读
  无新增；恒等 三档 双账 并排 不覆盖（704=232+472 在案 ∥ 704=300再现+
  404未再现 实算）；292 波 环缩 归因 更正 续记（自引 伪影 消失 早于 292
  语料 变化）；产物 checks/logic-residual-reconcile472.json + 可复跑 幂等
  脚本 scripts/reconcile_residual472.py；check_drug_corpus 第十段 随动 扩
  472 对账 节 门禁 全绿；CORRECTIONS C-034。与 495 划界：只动 checks/ 逻辑
  对账件 与 另册，corpus 取源/manifest 零碰；CHANGELOG 冲突 并集 解。

- feat(us-ny-35): 非合并型 35 部「流」层口径落地（主人 2026-12-29 拍板，并入
  分支 usa-auto-confirm——与例外条款同链：新通道确认走 B 条例外通道，
  文件面仅 cmd/CHANGELOG 两处加法重叠，另切分支必撞）：① 实核 35/35 树根
  repealed=false 零整体废止，历史挂账类为零；② 采证 2026-12-29 UTC 实采
  33/35（LEH/NNY 空壳 fail-closed 拒入，无正文例外挂账转人工）；③ 入库
  33 法 1,234 条：UNCONS 30 州法律/US-UNC 878 条、RULES 2 州规章/US-RUL
  155 条、CNS 宪法/US-CON 201 条；④ 22 NYCRR 通道：nycourts 自署 LII 承载
  程序化直取（curl 200 旁路证实，浏览器降为旁路验证），试点批 500–540 与
  600–1500 两栏在册 925 节、实采 839 节（86 空壳采后验拒入），入库 84
  part 839 节州规章；⑤ dict_doc_form 加法登记 US-UNC/US-RUL/
  US-CON，Request.DocForm 写入通道；⑥ 机器确认 117 件零例外（累计
  9,904 件机器 confirmed，台账 260,024 恒等闭合）。

- feat(autoconfirm): 例外条款——官方政府结构化源机器自动确认（分支
  usa-auto-confirm，主人 2026-12-29 拍板 B）：① 纪律条文：AGENTS.md 人工
  复核纪律改为「默认 pending，满足例外条款者除外」，四判据＝官方结构化源
  ＋采证全 2xx 留证在案＋schema 校验全过＋零冲突无未决注记；② 代码：
  ingest/autoconfirm.go 通道登记册＋逐文档实核（判据可审计，review_log
  依据可回放）；CLI `openlaw-us -auto-confirm`（默认离线，复跑幂等，机器
  署名固定）；③ 追溯执行（例外通道第一次运行）：纽约州法 102 法与联邦
  COMPS/ECFR/FR 三通道逐件实核（数字见提交记录）；人工只处理例外类。

- feat(us-ny): 纽约州法全量升格（分支 usa-ny-full，主人 2026-12-28 指认
  梁案最小集 16 条不反映 NY 应有体量）——① 盘点实核：Laws API 137 部逐部
  枚举，法典型 102 部（CONSOLIDATED 94 + COURT_ACTS 8）实数叶子 39,371，
  零截断；② 整树通道 `openlaw-us -ny-collect-full / -ny-ingest-full`：逐法
  `?full=true` 一次带全法全文，同一 HTTP 纪律（robots 前置/限速/留证只追加/
  剥 key）+ 采后即验 fail-closed，实采 102/102 留证 148.8 MB 入
  incoming/us/NY/trees/；③ 入库 102 法 39,364 条全部州法律待复核（法名照录
  info.name，逐条修订日照录 notes）；28 日最小集 3 法文档经 AutoExpirePrior
  闭合为一日历史区间（16 条原行不动）；复跑 skip_dup_db 102 零写入；
  ④ 挂账 35 部非合并型（UNCONSOLIDATED 32 / RULES 2 / MISC 1）记
  sources-states.md §1.1；同日重建机制已建并过门禁未触发（实采跨日）；
  ⑤ 新测试三组（整树解析/全量入库含重建幂等/法典码登记门禁 102 部单射）。

- feat(us): 美国法域整合收口——COMPS 联邦法律与 FR 行政命令两通道落地
  （docs/sources-us.md §6 2026-12-28 整合轮）。实核订正：COMPS 一包 =
  一部 Public Law 编纂文本（非 U.S. Code 按 title）；新增
  `parse/comps.go`（statuteCompilation 元数据 + 顶层 section 解析，同号
  节按原文顺序并入）与 `parse/frpres.go`（FEDREG 日报 PRESDOCS/EXECORD
  抽取 + 原文字节切片 fail-closed）；入库 runner `ingest.RunCOMPSIngest`
  （law=公法 us_comps_*，联邦法律，生效日取 meta approvedDate）与
  `ingest.RunFROPSEIngest`（law=令 us_fr_eo*，行政命令，生效日取 EXECORDR
  签署日，全文即一节）；CLI `openlaw-us -ingest-comps / -ingest-fr-eo`，
  留证侧 FR 专用 `RunFRAnnualEvidenceYears`（2011 起年度 zip 不进 sitemap
  树，在册走清单、不在册按 bulkdata 路径直取；`-fr-years` 分批）。实跑：
  COMPS 1,118 包 508.9MB 留证 → 1,094 法 / 49,744 条入库（挂账 24：
  撞号 14 / 无节构 9 / 无日期 1，恒等式闭合，幂等复跑 0 新增）；FR
  2024–2026 年度 zip 435.5MB 留证 → 330 令 / 330 条入库（挂账 3：
  同号修订 1 / Decision 类 2），全部 pending。usPackageMaxBytes 256→512MB
  （FR 年度 zip 实测 188MB）；新增测试 7 个（解析器×2、入库×4、FR 留证
  形态×1，离线夹具）。
- feat(us-ny): 纽约州法通道落地（分支 usa-state-jurisdictions，主人 2026-12-28
  拍板「把州法域也搞进来」，动机：梁杰财案暴露州法 0 条缺口）——
  ① 取源实核 docs/sources-states.md 新立：NY 主通道 = legislation.nysenate.gov
  Open Legislation Laws API（州议会自建，文本转载自 Bill Drafting Commission
  系统，robots 全开放、免费 key、自署 free for any purpose）；49 州+DC 三档普查
  （A 可自动化 10 / B 人工可达 15 / C 本网络不可达待复测 25，本网络口径如实）；
  ② schema v24：effect_level 加法式扩「州法律/州规章」（十二步重建照先例、
  迁移前自动备份），DeriveJurisdiction → US，两级入 nationalEffectLevels 护栏，
  州法层级登记 docs/design-multi-jurisdiction.md §2；
  ③ 库层 runner ingest/ustatesny.go：与联邦通道同纪律（robots 前置 fail-closed、
  ≥2s 限速、原始 JSON 留证 incoming/us/NY/ 只追加、import_log 剥 key 留痕、
  写路径同一 Importer、pending 人工闸口、幂等复跑 skip_dup_db）；
  `openlaw-us -ny-collect / -ny-ingest`（key 经 -ny-key 或环境变量，不进仓库
  不进日志）；④ 梁案最小集 16 条实采实核（PEN 攻击/gang assault/谋杀分级/
  过失杀人 + CPL 少年定义/传票 + FCT 家庭法院管辖/Raise the Age 少年司法，
  初稿 4 条 404 订正过程留痕），争点↔条文对账进门禁测试；⑤ 回归：
  go test 全绿（采证/入库/幂等/迁移/对账五组新测试）；实跑：采证 16/16
  留证 139 KB 入 OpenLawData incoming/us/NY/，入库 3 法 16 条州法律待复核，
  复跑 skip_dup_db 零写入。

## v0.3.0（2026-12-28）

发布概览（自 v0.2.2 以来 183 提交，分节简明；逐条记录见本节条目、git 历史与
 docs/tasks-opencourt-bridge.md 台账）：

- **跨法域通道扩展**：新增 6 条采集通道并配套薄壳 CLI（openlaw-hk/jp/tw/us）——
  HK（hklm1-0.1，清单对账＋XML 解析）、JP（e-Gov 法令検索 bulk/API）、
  TW（全国法规数据库＋条约协定纳入，层级以官方批量 dump 为唯一裁决源）、
  US（govinfo 两级留证＋ECFR 批量入库，同号 part 源码证据裁决）、
  VN（vbpl.vn，sitemap 留证＋离线解析）、NMPA（nbmgzh samr 43 件入库）；
  CN govcn 新增司法部行政法规库 xzfgm 注册源。各法域话术按 2026-11-28 拍板：
  取来源原文照录，无域内/域外相对表述。
- **数据模型**：schema v15→v23 全部加法式迁移（十二步重建照先例、迁移前
  自动备份）——effect_level 按来源站自署扩 JP 六级／HK 三级／TW 五级＋条约协定／
  VN 十四级／CN 四值（NMPA 全生命周期）；v21 同日零区间失效如实入库（TW 零区间
  3,353 件人工队列消化）；法域码 CN/EU/US/TW/HK/JP/VN 均为中性技术标识。
- **药典语料专项（item 146–293）**：三缺口取源批、2015/2020 两版增补本 2 件
  1,437 条入库、截断 10 条补录；880 待采分族处置 22 法 1,256 条闭合；逻辑二读
  704 件 100% 覆盖收口（另册归零，right 67／wrong 94 销项）；待类型化 74 块全
  done（rules 38,304 条分账）；办事流程 17 件补采＋例外清零。
- **质量门禁**：指南引法验实 lint（item 147）与双语对读门禁（item 150）独立成门，
  负控制 N1–N3／N1–N2 与分级四方对账；议案 lint 固定回归例常设。
- **本版修复**：① openlaw-element stats 对空库零输出——查明为数据缺席
  （element 表 0 行，OL-2 要件导入尚未在本库跑过，data/ 与代码路径均无误），
  按诚实展示纪律修为如实报「构成要件 0 条」＋可见补救指引（import -in -apply），
  带同包测试；② 指南/双语两份 spec 的 rules.jsonl 字节锚漏随动（af0705e 合法
  重写 20 行未重钉）——按既有重钉纪律补钉，三 lint 门禁复绿。
- **文档**：docs/sources-* 各法域细则 22 项更新（来源实查、层级枚举、配额窗口），
  与采集实现同步。

- fix(checks): logic 二读 161 件 收尾——56 件 246 波 + 105 件 186 波
  异上下文复读裁决，全库 704 件 二读 覆盖 704/704 收口（item 291，
  2026-12-19，分支 phase-logic-read2-close）。待二读 另册 余 161 件
  销项：right 67 / wrong 94 / unsure 0，错率 58.4% 超 50% 止损线
  ——沿 193 波 教训 先怀疑机检：误报集中于 机检捕获 伪影 17 簇 91 件
  （OCR 形近/异体字/全半角/尾点 转录差 12 簇 71 件 + 截断候补/条款
  附加 5 簇 20 件）；真异文 11 簇 43 件 判 right（跨版 定义 用词与
  结构 实义 差异 实核 在位）；引文环 24 件 非 193 波 自引 伪影 同类
  ——自引 7 件 xrefs 现态 解析 回 本文 自指、引用环 17 件 现态 逐跳
  复核 闭合，皆 判 right；数值矛盾 3 件 异主语异量 盲区 误报 判
  wrong。止损报数 不停摆：另册 161 件销项落盘
  logic-second-read5.jsonl；待二读 另册 收缩至 0 行；门禁 第十段
  二读 文件列表 扩为 五份 82+4+17+440+161=704 行 二读 + 0 行
  待二读 ＝ 704 件 findings 并集恒等（两段口径 恒立，第二段 归零），
  负控制 沿用。二读脚本 second_read291_wave.py，台账
  续记_item291，对账报告 logic-read2-backfill-report.md。门禁：语料段
  全绿（含 第十段 并集恒等）；Lean 门禁 4060/4065 在证 挂账——三
  worker 同机 抢 CPU 两轮 3600s 超时，剩 Gz849442 重模块 单写者 在证，
  待 lake 完 复跑 盖章（缓存 二轮 秒级），如实 记 不假称 全证。

- feat(corpus): 取源收尾批——2015 截断 10 条 补录 + 增补本 品种 正文
  2 件 1,437 条 入库 + 卷首/前驱 残留 记档（item 292，2026-12-17，分支
  phase-source-close）。40 截断 条 实 分解 为 四部 辅料 见二部 品种 正文
  互引 19 条（转录 设计 非 截断）+ 目录 页 2 + 空文 1 + 品名 截断 19；
  品名 截断 19 中 10 条 2020 镜像 可稽 精确 锚 未 混版 补录（六甲蜜胺
  片/胶囊、盐酸纳美芬 注射液、硝普钠 注射用硝普钠、注射用硫酸普拉睾酮钠、
  氯贝丁酯、硼砂——全 二部 品种），余 9 条 镜像 不可锚 如实 记 残留 升级。
  2015 卷首 无 专档 源（2020 镜像 卷首 属 2020 混版 禁；官网 下架 无 官方
  电子稿 通道）采不到 如实 记 残留 升级。增补本 品种 正文 双轨 镜像 取源
  入库 2 件 1,437 条：2015 第一增补本 1,203 品种（2015 一/二部 在 而 2020
  一/二部 不在 双验 1,742,225 字符）+ 2020 第一增补本 234 品种（2025 在
  而 2020 一/二部 不在 416,630 字符）= 1,437 条 新采 无 重复 品名
  （ydwc-2015-supp1 / ydwc-2020-supp1，恒等 按 \n 计，level 药典），2018年
  第41号 增补本 公告 在档 为 参照 锚。201 修订版 前驱 无 公开 电子稿 通道
  采不到 如实 记 残留 升级。数字：documents 2,074→2,076 / articles 38,311→
  39,748 / xrefs 90,548 恒等 / rules 20,731 零扰动 / matters 70 不动；
  level 药典 12→14；待类型化 另册 typing-untyped-dump-source-close292.jsonl
  1,437 行。随动：登记册 B7-YDWC 12→14 件 19,003 条 / B2-YDWC 8 件 7 条
  不变，块恒等式 不破，文体族 A 89 / B 1,958 / HIST 3 / HIST2 24；
  logic 机检 随动 findings 704→314 件（环 缩——增补本 入库 + 截断 补录
  令 互引环 重排，二读4 的 440 行 中 390 行 CIRC 裁决 对象 随 环 缩 永久
  消失——沿 175/246 先例 不 补假裁决，result 台账 续记_item292 段 声明
  失配 390 行 已 对账（裁决 在案 对象 已 换 389 wrong + 1 right），并集
  恒等 改为 sr_in 153 + pend 161 = 314 过；监测 2015 版次 增补本 入链、
  guideline 690 件 1:1 不破；台账 基线 重算 新旧 并排 链 续记
  （2,074 挂账 入 C-031 段，shards 2074→2076，S001 1,673 恒等 待采 1,382
  恒等 S002 208 恒等）。门禁：check_drug_corpus / check_rules_registry /
  check_monitoring 三绿 + 负控制 沿用 全检出；check_drug_lean 2,076 件 ×
  3 定理 全证 绿；三 lint 回归例 + 双语 门禁 零回归。CORRECTIONS C-031 在案。
- feat(corpus): 880 待采分族处置批——22 法 新采 + 同名闭合 + 豁免/残留 如实
  分族（item 293，2026-12-17，分支 phase-backlog-families）。待采台账 1,382 处
  先分族（checks/backlog-families.json 恒等 1,382：A 挂账主体 745 / B 修法史 134
  划界 / C 实名 非省级 167 / D 省级 后加 158 并册 / E 四位码 176 划界 / F backscan 2）
  再 逐族 处置：① 能取源 的 取——采 22 法 1,256 条（flk 9 法 官方 docx 通道 +
  官网 13 法 文号/令号/施行日期 双源 核对 在案，取件 一律 curl 防 chunked 截断，
  异名 同源 复用 4 法 20 处 不重采）；② 语料内同名闭合 3 法 4 处（年版 错位 者
  改判 历史 残留 不硬闭）；③ 豁免 28 法（CERT_EXEMPT 证照/表单/无条结构 如实
  记 因）；④ 残留 56 法 129 处 如实 记台账（宗教事务 办法 官网 附件 404 在案）。
  恒等 重钉：documents 2,074→2,096 / articles 38,311→39,567 / xrefs 90,548 恒等
  （闭合 617 处 归属 重写，external 1,391→774）/ rules 20,731 零扰动 / 待类型化
  另册 1,256 行 在案；登记册 A 89→111 件 归 既有 块 74 块 恒等 不破 done 72 /
  unclaimed 2 不变。划界 292 领地 零扰动（B/E 两族 不碰）。台账 基线 重算 新旧
  并排 续记（待采 1,382→765 / S002 208→261 闭合目标 条文级 待核 入册 / 待采
  索引 423→360 / 分片 2,074→2,096）；formalisation sources 2,037→2,059 随动；
  双语/lint 字节锚 随动 重钉；指南 lint 口径 钉死 45→96 / 41→42 / 5,459→6,072
  复算 双侧 同源 重钉，台账 PASS 重生成。CORRECTIONS C-031 在案。
- feat(corpus): 小尾巴清零批——9 品名 截断 全销 + 2 目录附件 入库 +
  修法史 1 件 + 外挂账 台账 + 二读 续裁（item 495，2026-12-30，分支
  phase-tail-clear）。① 292 ① 余 30 截断 销项：9 品名 截断 全销——5 条
  2025 官方 镜像 补录（沿 292 ① 先例 只 销 articles 行 文本）+ 4 条 蒲标网
  同源 上游 补全（益血生胶囊/盐酸氮卓斯汀 原料药/片/鼻喷雾剂，转录源
  yaobiaozhun 与 蒲标网 ouryao 同 id 空间 上游 完整 文本 同 id 同 页码 锚）。
  目录 2 条 残留 升级 记档；互引 19 条 抽 3 复核 确认 转录 设计 记档。
  ② 2015 卷首 残留 升级 记档（flk 无 药典 / 国务院公报 DNS 不通 挑战 失败）。
  ③ 201 修订版 前驱 试采：医疗器械监督管理条例 2017 修订 本 入册 修法史 层
  （flk 官方 docx 80 条 14,131 字符 题注 完满 记 三版 沿革）；2000/2014 本
  残留 升级 记档。④ 增补本 目录附件 2 件 采到 入库（41 号 .doc / 126 号 .pdf
  官网 直链 实采 → ydwc-2015/2020-supp1-mulu）。⑤ 9 件 外挂账 入
  checks/backlog-ledger.json 台账（来源/渠道/状态 三列）。⑥ 7 件 待二读
  裁决 归档 + 续裁 3 件 同族 行（全 wrong）。恒等 随动 重钉：documents
  2,098→2,101 / articles 41,004→41,086 / xrefs 90,548 恒等 / rules 38,304 行
  恒等（82 条 另册 不重起草）。待类型化批 BF_IDS 扩 含 jlqx-2017 80 条。
  门禁 复跑 全绿；CORRECTIONS C-033 在案。
- fix(checks): logic 二读 456 件 销项——193 波 真二读面 440 件 异上下文
  复读裁决（item 246 ②，2026-12-17，分支 phase-logic-read2-backfill）。
  193 批 logic 新发现 456 件（394 自引观察 + 60 定义冲突 + 2 数值矛盾），
  其中 16 件 193 波 CONF 被 ① 批 80 行 重裁 映射 覆盖（沿 175 代 判据），
  ② 真二读面 440 件：right 1 / wrong 439 / unsure 0，错率 99.8% 超 50%
  止损线——误报集中于 ① 四位码引法自引伪影 393 件（193 批随动机检快照
  早于引法解析重钉，引法现态实指四位码可指他条非自引）；② 定义簇机检
  捕获伪影 44 件（截断候补/转录差/条款附加/检查法片段误归并）。止损报数
  不停摆：另册 440 件销项落盘 logic-second-read4.jsonl；待二读另册收缩至
  161 件（105 件 186 波 + 56 件 ① 批 defs 重排 挂账 标 246 波）；门禁
  第十段二读文件列表扩为四份 82+4+17+440=543 行二读 + 161 行待二读 =
  704 件 findings 并集恒等，负控制 沿用。二读脚本 second_read193_wave.py，
  台账 续记_item246_wave193，对账报告 logic-read2-backfill-report.md。

- fix(checks): logic 二读 80 行 CONF 失配对账重裁 销项（item 246 ①，
  2026-12-17，分支 phase-logic-read2-backfill）。186/193 语料随动机检令
  conflictingDefinition 定义簇 id 全段重排，三波二读 80 行 CONF 裁决
  finding 文本与重钉后发现失配（续记_item186 挂账）。按 175 先例逐行
  对账重裁：80→80 双射映射（72 行按 citation+文本唯一命中，8 行人工
  对账），76 行定义簇恒等 175 代判据沿用，4 行（加盟门店 021/022、
  直营门店 061/062）定义簇 2→3 字面实核条文原文后真异文维持——verdict
  零变更。旧 80 行归档 logic-second-read-conf80-archive.jsonl；三裁决
  文件就地覆盖行数恒等 82/4/17 不变；门禁第十段失配校验随动为
  续记_item246 销项声明（实算失配 0）。对账报告
  logic-read2-backfill-report.md，重裁脚本 reconcile_conf80_retrial.py。
- feat(corpus): 待类型化批类型化——B7-YDWC 药典 12 件 + B2-YDWC 公告 7 条
  1:1 起草 并 异上下文二读 收口（item 247，2026-12-24，分支
  phase-rules-typing-backfill）。① 起草 沿 116/155 文体族先例：B7 药典·法定
  标准 独立成族（本品为/系 定义段 + 应符合/应…课予 义务 + 罚则/许可 不入
  族），修一轮 如实记录——首轮二读 5 行 许可 抽样 4 误中 1 后 许可 模式
  移出 B7 族 重抽样 复跑 收口；LLM 判读表 B7 319 条 另册（QY/PZ/JS/DX 理由
  键）+ 判读表 B 追加 4 条 发布/增补本 公告 非规则·SX。17,573 条 续写
  rules.jsonl（续写不重写，首 20,731 行 字节恒等 核验 过），类型 义务 16,578
  / 定义 672 / 非规则 323（许可 0 / 罚则 0 如实）。② 异上下文二读：复核人
  opencode/Qwen4-35B-A3B（8 行 空回 降级 deepseek-v4.1-flash-free 如实），
  B7 分层 120 行 + B2-YDWC 全量 8 行（10b 先例）seed 20261224；行级错率
  12.5%（16/128，B7 13.3% / B2 0.0%）低于 16.05% 止损线，成本线 未触发，
  分歧 14 机器稿保留 复核并排（report-14 续记 不合并）；错率台账 六波
  并排 在案。③ 登记册 两块 unclaimed 认领销项：74 块 全 done，FIFO order
  4/5，块恒等式 20,731→38,304（分账 19,527 + 1,204 + 17,573），doc 恒等
  2,074 件 不重不漏 不破；门禁 新段 双绿 + 负控制 增例 三枚 + 生成脚本
  幂等 核验。逻辑 机检 不随动 如实 挂账：四文件 零扰动，台账 恒等 704 保持，
  对照 复跑 232 件 差 472 断点 残数 未 再现 沿 151 先例 挂账 此段 记录。
  check_drug_corpus 语料 本体 绿；Lean 串跑 未 收口 如实 挂账：四 worktree
  争用（load 510/12 核）撞 3600s/120s 双上限，olean 2,030/2,031 已证，
  Sjbj03 在案、Gz 孤儿 续证 中，收口 后 补验 报数 随动。
  双推 github+gitea 不开 PR。

- feat(corpus): 药典残留 2 处 补采批——2025 实施公告 新采 + 2015年版 正文
  4 部 入库（item 193，2026-12-18，分支 phase-pharmacopoeia-backfill）。
  ① 2025年版 颁布 公告 2 件 齐：29号 即 在档 tz-ydwc-01（核验 销项 零
  扰动，残次 文本 如实 保留）；32号 实施 公告 新采 1 件 tz-ydwc-08
  （nmpa 官网 实采，front-api 无 公告 节点 经 逐路 探实）。② 2015年版
  一/二/三/四部 正文 入库（目标 3 件 之外 四部 随批 第 4 件 采到即入库）：
  GitHub yijieshi/ChP-2015-Scrapy-Spider 转录 实采 5,673 条，双源核对
  （67号 官方 目录 附件 本批 nmpa 附采 四位码 码表 311 条 逐名 对账 +
  2025 电子稿 恒等 抽验 4,717 对）；截断/空文 40 条 如实 保留。documents
  2,069→2,074、articles 32,637→38,311、xrefs 64,575→90,548（四位码 引法
  25,965 行 实指 25,789 悬空 176 如实 ；67号 目录 引法 external 1 行 替换
  为 4 部 可指 4 行）。rules.jsonl 20,731 零扰动；待类型化 另册
  typing-untyped-dump-backfill193.jsonl 5,674 行；登记册 B7 12 件 /
  B2-YDWC 8 件 随动 待认领；logic findings 248→704 件 待二读 另册 456 件
  波次 193 分记；监测 2015 版次 in_corpus partial→true；台账 基线 重算
  新旧 并排（2074 分片 全证）。门禁：check_drug_corpus / check_rules_registry /
  check_monitoring 三绿 + 负控制 沿用；CORRECTIONS C-030。双推
  github+gitea 不开 PR。

- fix(checks): 合态门禁销项批——178 新采 14 件 归族建块 + logic 机检
  随动 二读 另册（item 186，2026-12-17，分支 phase-pharmacopoeia-sources）。
  ① check_rules_registry 红 销项：classify 随动扩——药典 8 件 → 新文体族
  B7 药典·法定标准 建块 B7-YDWC；药典委 公告 7 件（tz-ydwc-01…07）→
  B2 族 新块 B2-YDWC（自 B2-QT 按机构前缀 分出）。两块 unclaimed 待认领
  （11,893 药典条 + 6 公告条 待类型化 另册 在案）；登记册 72→74 块，
  块恒等式 20,731 不破、doc 恒等 2,069 件 不重不漏、文体族口径
  A 89 / B 1,953 随动 齐，负控制 四例 沿用。② check_drug_corpus 第十段
  红 销项：check_logic_family 全新跑 随动 178 语料（复跑 字节恒等 自稳）
  findings 103→248 件（+145：引文环 24 全部 药典 四位码 内部 互引、
  数值矛盾 3、定义冲突 118）；二读 三波 103 行 恒等 不破，145 件 待二读
  如实 另册登记 logic-second-read-pending.jsonl（复核人 未署名——登记
  非裁决，不补假裁决）；并集恒等 扩 两段口径（103+145=248）+ 负控制
  沿用 增例 二枚；脚本 make_logic_pending_ledger.py 幂等。失配 挂账：
  新定义簇 令 CONF id 全段 重排，80 行 裁决 finding 文本 失配（175 先例
  再失配），挂账 待 对账 重裁，台账 钉 result 续记_item186 段 实算 恒等。
  门禁：双门禁 绿 + check_rules_typing / check_monitoring / check_procedural /
  check_guide_lint / check_bilingual 零回归；CORRECTIONS C-029、report-10
  续记 并案；语料 / rules.jsonl 零扰动。双推 github+gitea 不开 PR。

- feat(corpus): 药典三缺口取源批——2020/2025 两版正文 8 件 + 公告 6 件
  入库（item 178，2026-12-15，分支 phase-pharmacopoeia-sources）。2025年版
  走 药典委官方电子稿 2025.chp.org.cn/front-api 全目录遍历，取源命中
  6,337/6,337 = 100% 零失败（4 件 6,337 条 品种/通则）；2020年版 无官方
  电子稿，走 GitHub flyrae/PPRC 镜像 docx 解析 4 件 5,556 条（OCR 噪声
  如实保留）；颁布/实施/增补本 公告 6 件（2015年第67/105号、2018年第41号
  增补本〔新发现〕、2020年第78/80号、2023年第126号增补本）。documents
  2,055→2,069、articles 20,738→32,637、xrefs 7,863→64,575（+56,712 依据
  引法：语料内命中 55,063 / 悬空 1,625 如实 / 公告→书 22 / 外部 2）。新
  档位「药典」先行入 ALLOWED_DOC_LEVELS；通则/指导原则 1,193 条 四位码
  补 article_no/art_index 使引法可指。rules.jsonl 20,731 零扰动（19,527
  现行 + 1,204 历史 不动），新采 11,899 条待类型化另册
  checks/typing-untyped-dump-ydwc.jsonl（item 170 先例）；B7 药典·法定
  标准 家族只挂 FAMILIES 不入 families_completed。恒等式 重钉 按 `\n` 数；
  triage-baseline 随批 重算（S001 17→1,664 悬空+公告 结构节引法、S002 208
  不变、S004 待采 1,205→1,207、shards 2,055→2,069，2,069 件 × 3 定理 全证）。
  监测 随动：2015→2020 更替链 经 67/78 号公告 验实 转 confirmed（predecessor
  unknown 清零）；2020 僵尸引法 24 处 逐条锚定 在档条目（可锚 6 处维持 中，
  未锚 3 处 正文区 降 弱），superseded_alerts 附逐件引称锚。KnowledgeGraph
  清单 对照 逐区覆盖 100%（±1 件 分区头条目口径 差异 如实 记 statement）。
  缺口 4 项 如实 记 CORRECTIONS C-028（2015 正文 五册 无 电子稿 通道 /
  增补本 正文 与 附件 未采 / 2020 镜像 OCR 噪声 / 公告 附件 未采）；
  任务指针 memory/drug-report-draft-1215.md 三处 未寻得 亦 如实 记。
  门禁 全绿 并排 在案；双推 github+gitea 不开 PR。

- merge: 排队两项统一合 main——phase-logic-defs-repin（item 175）→
  phase-history-read-accept（item 176）（item 179，2026-12-23，分支
  merge-queue-179）。合并图：main ef70408（含 171 指南 lint 销项、
  553f604 xrefs 补钉、150 双语对读）→ 并 175 臂 74a8aa9 → 并 176 臂
  0b7ee3b → 恒等重钉 9e0e1bd。冲突处置：CHANGELOG 与 tasks 台账只追加；
  CORRECTIONS 撞号避让——171 已占 C-023 并钉入 lint-spec 字节锚，
  175 臂条目顺延 C-024 并移册尾；report-10（175 续记）与 report-13
  （176 续记）并排不合并；manifest 自动并集（rules_registry 段 176 与
  恒等式段零交叠）。合并态恒等重钉两枚（均为 main 上已红的先carry）：
  manifest.procedural.matters 随 171 实算（sha 0139d7d3…／101,597 B，
  171 改 matters 后只重钉了 xrefs）、bilingual-spec xrefs 字节锚随 171
  实算（97f1f9ed…／2,272,793 B，150 锚先于 171 落盘）。恒等式口径
  2,055 件 / 20,731 条（19,527 现行 + 1,204 历史）分账核对；170 办事
  流程补采未落 main，口径不随动。合并态门禁全绿：backfill→reconcile→
  build_standards 链＋check_drug_corpus 全段＋check_logic_family＋
  check_rules_typing＋check_rules_registry＋check_monitoring／
  check_procedural＋check_guide_lint＋议案/指南两 lint＋check_bilingual＋
  test_recall_seeded＋lake 2,055 件 × 3 定理＋go 套件（gofmt/vet/test）
  ＋node --check＋桌面双构建。双推 github+gitea 不开 PR。

- fix(checks): logic 二读裁决 defs 重钉对账——失配 43 行重裁
  right 34 / wrong 9 + 旧裁决归档并集 + 三波错率续记（item 175，
  2026-12-16，分支 phase-logic-defs-repin）。151 defs 重置重钉 41 个 id
  （LOG-CONF-023…063）致前两波裁决失配 43 行（41 真重钉 + 005/006
  截断候补标注字面重导），按重钉后内容对照条文原文逐簇重裁：
  误报 9＝括号转录差 3 + 断行截尾 4 + 截尾碎片与定语伪影 2；005
  严重伤害 unsure→wrong（9 字短形严格前缀命中截断候补）、006 维持
  wrong。并集纪律：旧 43 行归档 logic-second-read-repin-archive.jsonl，
  三裁决文件就地覆盖（行数恒等 82/4/17，第十段并集恒等不破）；
  复跑脚本 scripts/repin_logic_verdicts.py、对账报告
  logic-repin-reconcile-report.md、CORRECTIONS C-024（171 已先行占用
  C-023，撞号避让顺延）。错率三波并排
  不合并：32.9%→31.7%、50.0%→0.0%、70.6% 不变；全库 103 件 38 wrong /
  0 unsure。门禁：check_logic_family 复现 103 件字节恒等 +
  check_drug_corpus 第十段全绿；语料 / rules.jsonl / registry 零改动。
  双推 github+gitea 不开 PR。

- fix(corpus): 挂账销项批——指南 lint 人工处置 7+9+1（item 171，2026-12-22，
  分支 phase-guide-backlog）。G10 归属存疑 7 处简称补全销项（sj-sd-01
  原文简称「药品经营和使用质量管理办法」缺「监督」，target_title 补全
  为全称，raw 照录，CORRECTIONS C-023 并排记新旧）；G12 材料书名号引法
  无锚 9 项逐处在指南原文显名引法定位，matters.jsonl 7 件加法式新字段
  material_anchors 补事项级锚（锚＝指南自身文档）；G6 裸条号 1 处
  （sj-gz-17 第三条）沿 3-3 先例：法名级补归属销项（spec cited_laws 登记
  遴选方案→sj-gz-18 印发载体），条文级照录挂账（方案正文未采）。
  复跑：lint 强错误 0／slips 0／13 缺口全绿，check_guide_lint 负控制
  N1/N2/N3 沿用全检出＋口径钉死 22 项更新；既有三 spec 回归字节恒等。
  残留如实：效力记档 1 处＋程序正文挂账 12 件＋容器页 12 件。

- feat(checks): 双语对读试点——药品管理法实施条例 2002 双版本 86 条
  逐条对读台账＋报告＋独立门禁（item 150，2026-12-15，分支
  phase-bilingual-reading）——hk/macau 双语对读法的中文双版本适配
  （主人 12-15 拍板顺序第 5 条）。对象＝ypstl-2002-1（2002 制定本，
  86 条）vs ypstl-2002（2019 第二次修改本，80 条），2016 修订本
  ypstl-2016 全文作修法归因中间证据（语料元数据认定原版＝ypstl-2002-1，
  任务书标签出入如实记档）。对读恒等 86＝80 配对＋6 删条
  （666 号决定：删 32/48/49/50/51/75，33→32、42→41，后续条号位移；
  709 号仅删一处短语条数不变）。分级：全文一致 69／技术性 2（标点、
  门户页面残留）／实质性 15（含删条 6）／unknown 0；条号漂移 49 条；
  引法错位 0 例（内引 6 处全闭合：第二十一条→第二十条同号稳定，
  原七十五条内引 48-52 随条同删；外引《药品管理法》/《价格法》跨版
  一致）；修法归因 2016×14、2019×1。xrefs 引本条例各版 65 条按对读
  结果标版本适用性（新版适用 57／仅历史 8），记档不改 xrefs 本体；
  任务书 84 条与现语料 65 条口径差如实记档待核。产出
  `checks/comparison-ledger.jsonl`（86 对照＋65 标注，含证据行号）＋
  `checks/bilingual-report.md`＋`checks/bilingual-spec-2026-12-15.json`，
  三件全部由 `scripts/make_bilingual_ledger.py` 从语料生成可复跑；
  门禁 `scripts/check_bilingual.py`（四文件零扰动字节锚／对读恒等
  1:1 覆盖＋映射规则复算／四方分级对账 14 项／负控制 N1 删台账行・
  N2 翻分级全检出）。既有门禁链全绿零回归。双推 github+gitea 不开 PR。
  挂账：2019→2026 条号映射未判、tz-ypdwq-385 按名引 79 条未标注、
  84 vs 65 口径差待主人核对。
- feat(corpus): 办事流程 挂账 销项 批——17 件 补采 入库 + 4 例外 清零 + 3 缺口 记入 + sd-15 期限 补录（item 170，2026-12-15，分支 phase-proc-backfill）——12 容器/例外 件 的 事项 正文 与 8 残片 的 整页 正文 经 子页 补采 / 图片 正文 双引擎 OCR 转写 / 附件 全文 随动 入库 / 例外 替换 重洗 四路 销项 17 件；4 件 纯残留 例外 清零（PURE_RESIDUE_EXCEPTIONS 4→0，4 件 替换 后 达 清洗 恒等）；3 件 缺口 维持 原状 如实 记（sj-nm-19 栏目 渲染 后 无 事项 正文 维持 unknown、sj-xj-19 质量 公告 正文 真空 维持 partial、sj-sc-14 视频 无 文本 维持 partial）；sj-sd-15 依申请 答复 期限 20 工作日 可 延长 20 补录 入 matters 时限 档（raw 照录 原页 整页 文本，语料 条文 截断 文本 缺口 如实 记 note）。matters 升档 如实：structured 13→20、partial 45→49、unknown 12→1；7 新增 件 的 新条 待类型化 另册 登记（checks/typing-untyped-dump-procbackfill.jsonl，rules.jsonl 4,033 sj rules / 19,527 现行 + 1,204 历史 零扰动）。恒等式 重钉 按 `\n` 数：articles 20,731→20,738、documents 2,055 件 恒等 不变、xrefs 7,848 处 不变、manifest counts/files/phase4_typing_hist/split_identity/procedural 节 随动 更新；既有门禁 零回归：check_procedural 绿（70 件 恒等 + 0 例外 + 6 对 时限 算术 0 违例）、check_drug_corpus 绿（2055/20738/7848 恒等）、check_rules_typing 绿（19527+1204 1:1 + 7 待类型化 另册）、check_guide_lint 绿（口径 随动 131/70 + 负控制 N1-N3 全检出 + 三 spec 回归 零变化）。双推 github+gitea 不开 PR。

- feat(checks): 修法历史（尾批）3 件 185 条独立二读收口——登记册 3 块
  unclaimed 认领销为 done（item 176，2026-12-17，分支
  phase-history-read-accept）——异上下文复核人（pi-coding-agent，
  复核人≠起草者：起草为 item 116 会话脚本模式＋LLM 判读）·件×类型
  条文分层抽样 44 行（ypfl-2015 24 / ypstl-2024 19 / ypsd-2024 全量 1，
  seed 20261217 可复现），裁决行序键控落盘
  `checks/typing-second-read-hist.jsonl`；行级字段错率总体 9.1%
  （4/44），分件 LAW 8.3% / REG 10.5% / RULE 0.0%，两道止损线未触发
  （ypsd 全量复读如实记）；4 行分歧均同文先例可稽的机器主导信号漏取
  （ypstl-2024#A067≡ypstl-2016#A067 罚则、ypfl-2015#A044≡ypfl-2001#A044
  非规则、ypfl-2015#A021≡ypfl-1984#A015 义务、ypstl-2024#A075 处分主导
  罚则），机器稿类型分歧保留、复核并排在案；错率续记台账五波并排
  不合并（32.9% / 50.0% / 70.6% / 5.8% / 9.1%，续记 `checks/report-13.md`）。
  登记册 3 块 append-only 收口（done 69→72 / unclaimed 0，格式不重构，
  FIFO 认领台账首登 order 1-3 写回 claim 四字段）；产物
  report-13.md＋typing-second-read-result-hist.json＋typing-sample-hist
  {,-meta}.jsonl；生成器 make_typing_sample_hist / make_hist_verdicts /
  make_typing_report_hist（三脚本幂等）；门禁 check_rules_typing 扩
  §10b（样本恒等/行序/verdict/result 实算/report-13 并排与台账）、
  check_rules_registry 扩 HIST 二读口径（44 行恒等＋悬空＋
  manifest.phase_hist_second_read 段校验＋负控制增 1 例），既有段零
  回归；零语料扰动（rules.jsonl 与四文件只读，manifest 恒等式段不动，
  只动 rules_registry 段＋新增 phase_hist_second_read 挂段）。双推
  origin+github 不开 PR。

- merge: 「要」批两臂统一合入 main——phase-logic-read2-item154（item 154）
  + phase-rules-history（item 155）（item 168，2026-12-15，分支
  merge-yao-arms-to）。合并图：main b808e71（含 146 办事流程结构层）→
  并 154 臂 ed2b974 → 并 155 臂 c2d86f6；合并期间 main 侧 item 147
  指南引法验实 lint 先行落 main（f59ebfe + a8f8ae4），跟随并入
  （只碰脚本/台账/门禁新增面，与两臂零文件交叠）。冲突三处并集处置：CHANGELOG 与
  tasks 台账只追加；manifest 五段冲突并集处置——三处 rules.jsonl 恒等
  按合并态实算重钉（20,731 条 sha256 2ec7414…）、登记册两文件并集后
  实算、146 的 procedural 段与 155 的 phase4_typing_hist2 段并立不删；
  rules-registry.jsonl 自动并集保住 146 复算改判（B6 义务→许可 1 条）
  与 155 的 HIST2 收口（done 69）两侧。恒等式口径 2,055 件 / 20,731 条
  （19,527 现行 + 1,204 历史）分账核对。合并态门禁全绿：backfill→
  reconcile→build_standards 链 + check_drug_corpus 全段（含第十段三份
  裁决文件并集校验）+ check_logic_family + check_rules_typing +
  check_rules_registry + test_recall_seeded + lake 2,055 件 × 3 定理 +
  go 套件；147 指南 lint 五文件字节锚随合并态重钉（rules.jsonl 一处，
  其余四锚不变，check_guide_lint 复绿含三 spec 回归）。双推
  github+gitea 不开 PR。

- feat(corpus): 修法史第二批 1,204 条类型化收口（item 155，2026-12-16，
  分支 phase-rules-history）——HIST2 另册 24 件（历史版本 17 + 修改决定 7）
  按阶段四同口径 1:1 类型化：机器起草＝母法族模式优先（复用 A 层段级
  信号与首段主导裁决，义务含推荐性技术课予判法照抄 B 层波）+ LLM 判读补
  （无信号 235 + 修改决定覆写 5 = 240 条逐条登记理由，新增
  `scripts/typing_llm_decisions_hist2.py` 与
  `checks/typing-llm-drafts-h2.jsonl`；修改决定 7 件沿 ypsd-2024#A001 先例
  覆写为非规则·SX）。类型分布 义务 803 / 许可 50 / 定义 28 / 罚则 154 /
  非规则 169；起草来源 规则模式 964 / LLM 240。独立二读＝异上下文复核人
  （opencode/Qwen4-35B-A3B，与 A/B 层同一复核人），三文体族（H2-LAW 法律 /
  H2-REG 行政法规 / H2-RULE 部门规章）分层抽样 120 行 24 件全覆盖
  （seed 20261216），行级字段错率 总体 5.8%（低于 B 层波 10.7%），分族
  LAW 11.4% / REG 2.8% / RULE 4.1%；两道止损线（成本：二读>手标一半；
  错率：超 B 层波 1.5 倍即 16.05%）三族均未触发；机器稿修一轮定稿
  （修改决定取证锚回正文 + 1 处理由键 JS→SX，8 受影响行复二读全 agree），
  续记 `checks/report-12.md`。rules.jsonl 续写不重写至 20,731 条＝全语料
  1:1（**分账 19,527 现行 + 1,204 历史**）；登记册 HIST2 24 块 append-only
  收口为 done（done 45→69，格式不重构，与 148 并集合并），恒等式重钉
  20,731；门禁 `check_rules_typing` 扩到 HIST2 口径（§10 恒等钉 19,527/20,731、
  §11 改 1:1+分账+二读+report-12 并排）、`check_rules_registry` 同步 H2 二读
  口径；manifest 新增 phase4_typing_hist2 段并 resync 三段 rules.jsonl 恒等式；
  语料 README 构成行更新至 2,055 件 / 20,731 条 / 7,848 xrefs。剩余挂账：
  修法历史 3 块二读未做（unclaimed 不变）、二读 7 行类型分歧机器稿保留
  并排在案待全量复核。双推 phase-rules-history 不开 PR，main 不动。

- feat(checks): 17 件 logic 新发现异上下文独立二读——真错销项 + 门禁并入
  裁决文件校验（item 154，2026-12-16，分支 phase-logic-read2-item154）。
  挂账批合并态新出 LOG-CONF-064…080 二读销项：5 right（药品簇 064–066
  真异文 + 裁量基准 079/080 与 143 波裁决一致）/ 12 wrong（批发/零售
  企业截断候补：tz-ypdwq-467 定义内断行截尾）/ 0 unsure，错率 70.6% 与
  前两波（32.9%/50.0%）并排续记不合并；全库 103 件发现二读覆盖 103/103。
  产物 checks/logic-second-read3.jsonl + sample-3 输入 + result 续记_item154
  节；id 复用注记（151 重置 41 个 id）入档，前两波裁决文件逐行重钉对账
  列剩余挂账；check_drug_corpus 第十段并入三份裁决文件合法性校验
  （id/kind 恒等 + 判据必填 + 82+4+17 并集恒等 + 负控制），全段绿。
  双推不开 PR。
- feat(corpus): 指南引法验实 lint——议案模板推广到指南类＋僵尸援引分级
  （item 147，2026-12-16，分支 phase-guide-lint，主人 12-15 拍板顺序
  第 2 条）——对象：sj-* 码系办事流程 70 件（matters 1:1），指南档 13 件
  （信息公开指南 10 件＋受理/申报类 3 件）。新建 `lint_guide_anchors.py`
  （spec 驱动，版本锚＝五文件字节恒等，全程只读零扰动）：G1-G10 复用
  ＋G11 依据法条锚点验实（matters 115 处事项级依据逐处验：在档 68 处
  通过 67、效力记档 1 处〔sj-nx-11 引条例 2002，施行版 2026 在档〕、
  语料外照录 47 处；条/归属 0 缺失）＋G12 材料-依据对应（书名号材料
  引法 13 项无锚点 9 项记 gap 不硬判）；引法验实双口径：70 件主口径
  53 处悬空/效力/归属全零，参照族（sj 码系全量 6,889 处，含 277 件省级
  文件）悬空 31、效力异常 41、归属存疑 7 分级记档不裁决（cn-law-lean
  691 僵尸援引同族）；僵尸 L4 已废止文号命中 0＋文号照录 13 件。裸条号
  1 处（sj-gz-17 第三条，外部方案引法）列未处置-人工。产出
  `checks/guide-lint.{json,md}`；独立门禁 `check_guide_lint.py`（五文件
  零扰动恒等／分级对账 21 项＋口径钉死 21 项／负控制 N1-N3 全检出）；
  既有三 spec 回归产出台账字节恒等零变化；门禁登记入 AGENTS.md。

- merge: 挂账批两臂统一合入 main——phase5-closure（item 143）+
  phase-law-history-2（item 144）（item 151，2026-12-16，分支
  merge-item-151-two）。合并图：main e50bb58（含 148/149）→ 并
  f50a96a → 并 526b587。冲突三处并集处置（C-022）：CHANGELOG 与
  tasks 台账只追加；manifest draft_registry / rules_registry /
  monitoring 三节并立，documents.jsonl 恒等按合并态实算重钉
  （2,055 件）。并册口径：修法史第二批 24 件沿阶段五版本文档另册
  入 HIST2 族，1,204 条待类型化如实登记（check_rules_typing 新增
  第 11 段，A 层圈定 89 件不随动）；登记册 48→72 块（HIST2 24 块
  unclaimed，done 45 不随动）；恒等式重钉 20,731 = 19,527 + 1,204。
  合并态门禁全绿：backfill→reconcile→build_standards 链 + check_drug_corpus
  全段 + check_logic_family 全语料（86 件零丢失，新出 17 件续记
  report-10 二读挂账）+ check_rules_typing / check_rules_registry /
  check_monitoring + test_recall_seeded + lake 2,055 件 × 3 定理。
  双推不开 PR。

- feat(corpus): C 监测层——指导原则版本更替 + 药典标准失效（item 149，
  2026-12-16，分支 phase-c-monitoring，主人 12-15 拍板顺序第 4 条）
  ——对 690 件指导原则建版本链/同题替代关系，入档
  `checks/monitoring/guideline-versions.jsonl`（doc 行 690 件 1:1 +
  relation 行 368 条）：征求意见→现行 46 对（已转化）、现行→待转正
  征求 1 对（2026 修订版待转正）、修订版前驱不在档 201 条如实标
  unknown、转载等值 5 组（CDE↔大湾区）、第N部分系列 2 组（同系非替代）、
  公告指向 111 条（101 指向件在档 / 10 附件未建档标 unknown）；
  版本状态 current 578 / draft 112 / superseded 0（语料内无被替代指导
  原则件）。僵尸引用发现 25 条分级不裁决（强 1 / 中 4 / 弱 20）：
  强＝tz-ylcsj-1032 正文规范引用已并入的《医疗器械注册管理办法》；
  中＝20 件现行件引用 2020年版药典（2025-10-01 起收载品种条件性废止，
  superseded 报警不静默）。药典监测：2015/2020/2025 三版登记，
  2020→2025 更替 confirmed（证据 2025年第32号公告），2015→2020 前驱
  缺档标 unknown，三缺口如实列出（各版正文/颁布公告无档、增补本收载
  未逐品种核对）。新增 `scripts/build_monitoring.py`（幂等）与
  `scripts/check_monitoring.py` 独立门禁（1:1 恒等/关系方向复算/发现
  分级计数对账/报警不静默/unknown 如实/零扰动/负控制 3 例），既有段
  零改动；四文件与 rules/registry 零扰动，manifest 加法式挂 monitoring
  段。双推不开 PR，main 不动。

- feat(corpus): 规则块登记册（item 148，2026-12-15，分支 phase-rules-registry）
  ——rules.jsonl 全语料 19,527 条按 文体族×制度主题 分 48 块立完成度台账
  （lean-canadian-law 登记册模式 88 块 done 67/claimed 2/unclaimed 19 适配）：
  A 层 89 件 7 块（药品/器械/化妆品/疫苗血液/麻精毒药化学品/中药/综合通用）、
  B1 1 块、B2 按直属单位 3 块（药审/器审/其他）、B3 1 块、B4 按省 31 块、
  B5/B6 各 1 块、修法历史 3 件 3 块。状态 done 45 / verified 0 / unclaimed 3
  （修法历史 185 条已 1:1 起草、独立二读未做，待 FIFO 认领）。新增
  `checks/rules-registry.jsonl` + `checks/rules-registry.md` 双档、
  `scripts/build_rules_registry.py` 生成器（幂等）与 `scripts/check_rules_registry.py`
  独立门禁（恒等 19,527/不重不漏/状态合法/二读标记与 result 文件一致/
  零语料扰动 rules.jsonl 恒等式/内置负控制）。零语料扰动：rules.jsonl 与
  四文件只读，manifest 加法式挂 rules_registry 段；既有门禁零回归。
  双推不开 PR，main 不动。

- feat(corpus): 阶段五收尾批——四件发现二读裁决 + 公示稿 272 件 DRAFT
  登记 + 合并冲突残留修复（item 143，2026-12-15，分支 phase5-closure）。
  ① 合并态新增 4 件 logic 发现（LOG-CONF-060…063，conflictingDefinition
  slip）异上下文独立二读（opencode/Qwen4-35B-A3B，与 82 件首跑波同一
  复核人系谱）：2 right（裁量基准真异文，发现成立销项）/ 2 wrong（药品
  零售企业截断候补误报记判据），发现并排保留；错率 50.0% 与 82 件波
  32.9% 并排续记不合并（`checks/logic-second-read2.jsonl` + result 续记节）。
  ② 公示稿 272 件按 S-006 口径 DRAFT 登记（`scripts/register_draft_corpus.py`
  幂等，生成器组装段 `_phase5_draft_status` 同源字节一致已验）：417 件
  带 `doc_status`/`doc_status_reason`，现行态无字段可区分；恒等式现行
  计数口径不随动（counts 不动，manifest 新立 draft_registry 节）；
  results DRAFT 行 145→417（explanation 取逐件登记理由）；映射表 S-006
  随动；门禁新增第十一段（三方恒等 + 内置负控制）。standards-alignment
  缺口 ⑤ 销项。③ 合并提交 d608dfd 遗留在 report-10.md 的冲突标记修复
  （phase4 侧重复尾部与 report-11.md 逐行一致，去重零丢失）。复跑链
  register→build_standards_outputs→check_drug_corpus 全段绿（含 Lean 门禁
  2,031 件 × 3 定理）。双推不开 PR。

- feat(corpus): 修法史第二批 补圈+部门规章修改决定+扩样 24 件 1,204 条
  （item 144，2026-12-15，分支 phase-law-history-2）——两法一条例待圈版本
  补圈：ypfl-1984/2001/2013 本文 + 2013/2015 修改决定（主席令第八号/
  第二十一号，npc/gov.cn 官方；1984 镜像、2013 百科转写如实标源）；
  ypstl-2002-1/2016 本 + 2016/2019 修改决定（666/709 号）。部门规章
  修改决定能圈尽圈：37/86/28 号令三份决定（NMPA 官网 + gov.cn 公报）+
  五办法 2017 修正本合文本（gov.cn 2018 公报 5268789 切分）+ 三办法制定本
  + 进口办法 2003 / GSP 2013 制定本；在档 6 件挂版次记录字段（进口/GSP
  生效日版次链更正）。语料 2,031→2,055 件、19,527→20,731 条、7,581→
  7,848 xrefs；formalisation history 源 3→27 件钉死。predictive power
  扩样：流转 3→19 条（新增 16 ≥ 十条），GSP 2013→2016 修改 133 处缺陷 2
  命中 0.0 如实记、经营许可证 2004→2017 无缺陷分母 0 如实记。回归门基线
  重算（shards 2,055 / refs 7,848 / 待采 1,191 / 索引 398 / faults 恒等），
  lake build 2,055 件 × 3 定理全证；第九段版次链恒等 + history 源钉死 +
  复算样板自洽全绿。缺口挂账：互联网办法 2021 修正决定未钉（doc_no 令第
  26 号待复核）、蛋白同化/食品许可三办法修正本未采（语料外）、84 号附则
  废止原文未单采。新增 `scripts/build_law_history2.py`（切条 uncramp 预处理：
  挤行/章题粘连分条，交叉引用不误切）。
- feat(corpus): 办事流程结构层·事项级结构化 matters.jsonl（item 146 第 2 块，
  2026-12-15）——70 件 1:1 事项记录（structured 13 / partial 45 / unknown 12），
  材料/条件/步骤/时限 4 档＋公示期档/依据法条 115 处（条文级解析照抄＋件级
  标题对照＋语料外如实）；xrefs.jsonl 恒等式不动（事项级引用内嵌）；时限
  可解析 40/42、法定≤承诺 3 对 0 违例；CORRECTIONS C-017；生成器
  scripts/build_procedural_matters.py 含 70 件逐件定值表可复跑。

- feat(corpus): 办事流程结构层·门户残留清洗（item 146 第 1 块，2026-12-15，
  分支 phase-procedural-structure）——sj-* 办事指南/流程文件 70 件 227 条中
  49 件 50 条首都之窗类整页抓取件清洗页面导航/页脚/分享控件残留：清洗规则
  闭集成文 `scripts/procedural_common.py`（头部锚裁除＋残留行注册表＋逐件
  家具区块＋逐件行集＋行内页脚截断），逐字忠实（清洗后文本＝原文删行剩余，
  子序列机检＋残留复查 0）；4 件纯残留件例外如实保留（bj-12/hn-11/sx-13/
  sx-14）。随动：documents full_text/chars/sha 逐件重算、35 条 rules excerpt
  逐字片段随动、1 条复算改判（R-sj-ha-18#S001 义务→许可，原判定载体为页脚
  残留）、typing-coverage-b 与 manifest 恒等重钉。CORRECTIONS C-016 新旧
  并排 49 件。既有门禁段零回归。

- feat(corpus): 阶段四规则类型化 修法历史 3 件 185 条 1:1 收口（item 116 尾批，
  2026-12-15）——ypfl-2015（104 条）/ ypstl-2024（80 条）/ ypsd-2024（1 条）
  沿 A 层模式与母法族文体类型化；全语料 rules.jsonl 19,527 条 = 1:1
  （A 层 6,540 + B 层 12,802 + 修法历史 185）。四类+非规则：义务 113 /
  许可 9 / 定义 4 / 罚则 38 / 非规则 21；模式起草 155 / LLM 判读 30（29 无
  信号 + ypsd-2024 覆写 1：附件改条文混入信号，正文主导为修改废止决定）。
  母法同承逐条注明（ypfl-2019 / ypstl-2002 同旨条）；处罚引致归罚则沿
  B 层复判口径。门禁新增 §10（1:1/唯一/片段逐字/模式复算/判读表 H 恒等/
  覆盖度复算/全语料 1:1 声明），既有段零回归；二读并入下轮抽样。

- feat(corpus): 阶段五 logic 族检查开检（item 111，2026-12-16）——家族
  STANDARDS 五族映射 logic 族六 kind 首检。新增 `scripts/check_logic_family.py`
  机检器：circular（xrefs 有向图 2-环/3+ 环，自环剔除登记）、contradiction
  （clause 内强期限限定符/阈值期限并列闭规则）、conflictingDefinition（「X，
  是指Y」全语料归并，截断候补降级）、gap（制定指向对标题索引）、impossibleRule
  罚则倒置量纲归一子集；invertedRule 判据入档不开检。正则纪律：句读切 clause
  先行（防回溯灾难， 表格单元参与切分）、逐件增量落盘断点续跑。A 层全语料
  2,028 件首跑 82 发现（强错 18 / slip 64）出 `checks/report-10.md` 与
  `checks/logic-findings-01.jsonl`（family=logic + kind + severity 字段）。
  独立二读 82/82 全量（opencode/Qwen4-35B 异上下文，续记阶段四 10.7% 口径
  不合并）：错率 32.9%，circular/gap 通道 100% 真、contradiction/impossibleRule
  语义盲区 0% 并排在案。seed-L1…L4 埋错捕获 4/4 + NC-5 自稳负控制；
  `check_drug_corpus.py` 第十段 logic 合法性门禁内置负控制（段号避让 110 第八段 / 112 第九段）。NC-2 负控制
  修复（单条目清单末项无尾逗号致正则空转）。既有四文件恒等式零扰动，
  全链门禁绿。双推不开 PR。
- feat(corpus): 阶段五修法历史底座（item 112，2026-12-14）——predictive
  power 复算底座落地（成文 `docs/predictive-power.md`）：新收 3 件
  （ypfl-2015 药品管理法 2015 第二次修正本 104 条、ypstl-2024 实施条例
  2024 第三次修改本 80 条、ypsd-2024 国务院修改和废止部分行政法规决定
  全文单条），语料 2,028→2,031 件、19,342→19,527 条、7,523→7,581
  xrefs；documents 加法式版次字段（version_of/version_no/生效日/修正案
  来源，provenance sha256 钉死），formalisation 新增 history 节（现有
  sources 2,028 对不动）。ypstl-2002 元数据更正 1 处（expire 2026-01-16→
  2025-01-20，依 2024 决定自述施行日，C-015）。`check_drug_corpus` 新增
  第九段（版次链恒等 + history 源钉死 + 复算样板自洽，段号避让 110 第八段）；复算样板三流转
  跑通（实施条例 2019→2024 归属错位 23 处，10 年命中 0.1304；疫苗管理法
  基线分母 0 如实记）。回归门基线重算 shards 2,028→2,031。双推不开 PR。
- feat(corpus): 阶段五缺口清理批（item 110，2026-12-14，分支 phase5-gaps）——
  取源台账缺口 ①② 处置：部门规章 28 件源 sha256 补录（27 件留证 gzip 解压
  复算 + 1 件台账留证照录并勘正 retrieval 指向）；1,936 件语料层留证回补
  OpenLawData/provenance/corpus/（三件套 1,659 + 兜底 277，兜底策略四条定案
  成文 `fallback_policy`）；缺口 0。条例 2002 条数差额销项：语料 80 条 vs
  flk 官方 2019 合文本逐条核对全绿，2002 原文实测 86 条（旧记 84 勘正），
  差额 6 条 = 2016 一次修订删条（版本间正常删条非语料缺口）。figureSlip 盲区
  部分机械化：门禁第 8 段两检（raw 与目标条号一致检 + 并称量纲存在检，
  6,335 处 0 违例），seeded seed-D 召回 0/1 → 1/1；纯语义盲区成文边界 +
  人工抽样首轮 100/100 right（figureslip-sample.csv）。顺带：23 处法名裸引
  归属改指复核实测 23/23 resolved 销项；资讯类 63 件不入库定案理由成文。
  新脚本 backfill_phase5_gaps.py（幂等）；生成器 build_drug_corpus 组装段
  同源对齐可复跑；CORRECTIONS C-014 / report-10；standards-alignment 缺口节
  更新为已处置（①②④ 销项，③⑤⑥ 如实保留）。双推不开 PR。

- feat(corpus): 阶段四规则类型化 B 层收口（item 116，2026-12-15）——B 层独立
  二读与 report-11。异上下文复核人（opencode/Qwen4-35B-A3B，与 A 层同一
  复核人）对 150 行分层抽样（六族 17-35 行/族，seed 20261215）行号键控
  五轮复核；机器稿经四轮系统修订定稿：①许可窄化；②炮制工艺记载归
  非规则、页脚套语过滤；③列表页残片/统计减分字段/原则宣示过滤（沿 A 层
  二读先例）、政策部署键、应+动词课予补强；④定义/义务并存全文主导校正
  （复判 6/6 一致；B1 定义 295→130 全为从属术语解释句翻义务）。最终分族
  行级字段错率：B1 13.0% / B2 10.7% / B3 0.0% / B4 20.0% / B5 0.0% /
  B6 15.0%，总体 10.7% 与 A 层持平；止损线按族设，六族全部未触发；
  类型分歧机器稿保留、复核裁决并排在案续记修正议题。终稿分族计数：
  B1 义务 816/许可 2/定义 130/罚则 0/非规则 2,000；B2 1,254/23/45/185/
  1,336；B3 104/3/3/23/20；B4 1,686/55/86/793/1,186；B5 83/0/269/0/2,473；
  B6 86/4/5/5/127（合计 8,161/451/670/1,908/8,152）。门禁新增 B 层段与
  二读段（A 层收窄 A 口径零回归），report-11 并排表 150 行；
  rules.jsonl 19,342 条 = 全语料 1:1 维持。

- feat(corpus): 阶段四规则类型化 B 层批 6/6 收口（item 116，2026-12-15）——B4
  省级·办法裁量程序族 277 件 3,806 条 1:1（义务 1,648 / 许可 69 / 定义 99 /
  罚则 795 / 非规则 1,195）；B 层全量 1,939 件 12,802 条收口，rules.jsonl
  19,342 条 = 全语料 1:1。许可模式分族收口：prose 密集族（B1/B2/B4）改
  证据锚定窄模式（经批准可…、准予…、方可…上岗/配制、发/换/核/注销…证、
  可以不凭/配备、申请…证号形态），修三轮误中（调配检查员/拆分计算等 4/10、
  申请注册申报资料名词短语 310 处、经营**许可**误配经…许可与申请属于行政
  许可描述）；条文文体族（B3/B6）保留基座宽模式。B1 复批 许可 1→2 计入本批。
  六族计数：B1 义务 678/许可 2/定义 295/罚则 0/非规则 1,973；B2 1,264/23/57/
  185/1,314；B3 102/2/3/18/28；B4 1,648/69/99/795/1,195；B5 371/0/229/0/
  2,225；B6 86/18/5/4/114。门禁绿（A 层零回归）。

- feat(corpus): 阶段四规则类型化 B 层批 5/6（item 116，2026-12-15）——B1 指导
  原则·技术指导族 690 件 2,948 条 1:1（CDE 专栏 20 + 分中心 670；义务 678 /
  许可 1 / 定义 295 / 罚则 0 / 非规则 1,974）。技术指导文体族模式：应符合/
  需符合/宜/建议记义务、名词解释/是指记定义；罚则模式不入族（该文体无罚则
  章节，基座 处…警告 在说明书 prose 上误中 3 处已剔除）；目录/导航/附件
  题录残片记 CK，方法学 prose 记 JD 如实登记。提交前修两处：建议 防
  「意见和建议」名词用法、征求意见程序归 JS。门禁绿。

- feat(corpus): 阶段四规则类型化 B 层批 4/6（item 116，2026-12-15）——B2 直属
  单位·通告公示族 627 件 2,843 条 1:1（义务 1,247 / 许可 93 / 定义 57 /
  罚则 183 / 非规则 1,263）。通告体正文走 LLM 判读：公示发布 GS、印发施行
  与执行 SX、修改决定 JS、授权制定 WT、激励表彰 BZ、职责配置 ZQ、引致适用
  SY 如实分键；提交前抽样核对修三处系统性错归（表彰奖励误 GS、职责清单误
  JS、依照其规定误 GS），判读表重生成后剔旧重批。门禁绿。

- feat(corpus): 阶段四规则类型化 B 层批 3/6（item 116，2026-12-15）——B5 省级
  炮制规范品种族 272 件 2,825 条 1:1（义务 371【炮制】加工课予 / 定义 229
  本品为来源界定 / 非规则 2,225 品种条目属性记载）。条目文体族模式：
  【炮制】记义务、本品为记定义、性味归经/功能主治/鉴别/检查记 非规则·PZ
  品种属性键、品种题录记 CK 残片。门禁绿。

- feat(corpus): 阶段四规则类型化 B 层批 2/6（item 116，2026-12-15）——B3 省级
  条例族 3 件 153 条 1:1（山东药品使用 / 山西水资源 / 山西测绘；义务 102 /
  许可 2 / 定义 3 / 罚则 18 / 非规则 28）。条文文体族沿 A 层款级信号，另立
  所称…包括定义扩项；28 条无信号全部手工逐条判读（含 bcfl-54#A030 取水量
  核减记许可·沿频率许可收回先例、bcfl-54#A052 责令停止记义务·沿 A 层先例
  并留疑）。门禁绿。

- feat(corpus): 阶段四规则类型化 B 层批 1/6（item 116，2026-12-15）——按文体
  分族推向 B 层首批：B6 办事流程·指南公示族 70 件 227 条 1:1（义务 86 /
  许可 18 / 定义 5 / 罚则 4 / 非规则 114）。新体系
  `scripts/typing_phase4_rules_b.py` 六族各配引用/条文模式（条文文体族沿 A 层
  款级信号，指导原则/通告/炮制条目/办事流程各立族模式）；
  `scripts/typing_llm_decisions_b.py` 登记 B 层无信号 6,704 条逐条判读（另立
  CK 残片 / GS 公示 / PZ 品种条目 / JD 方法学四理由键）。rules.jsonl 续写
  不重写，rule_id 码系延续；`check_rules_typing` 扩 B 层覆盖段，A 层口径
  零回归；既有四文件语义不动。双推不开 PR。

- feat(corpus): 阶段四规则类型化扩量批（item 101，2026-12-15）——item 94 新收
  57 法把 A 层扩到 89 件 6,540 条，补齐 1:1 类型化缺口 3,867 条（新收 38 法律
  + 16 行政法规 54 件）：模式无信号 871 条逐条 LLM 判读
  （`scripts/typing_llm_decisions_item101.py` 登记，新增 QS 权属理由键；判读表
  477 → 1,348 条），其余走规则模式，四类计数 义务 4,132 / 许可 364 / 定义 132 /
  罚则 902 / 非规则 1,010；`check_rules_typing` 合并态全绿（悬空 0、片段逐字）。
  二读照批纪律：同一复核人（opencode/Qwen4-35B）异上下文 140 条分层抽样
  （89 件全覆盖、seed 20261214、宇宙 6,540 留档 meta），行级错率实测 10.7%
  （首批 9.3%，差异主要来自新收法律混合条文首段主导读法分歧），止损线未触发；
  续记 report-09。销两件遗留议题：首批 4 行类型翻判 + 16 行混合条文疑点按
  「机器稿保留、复核并排」入 report-09 专节。脚本修复：抽样器 LLM 补换循环
  误把 else 挂在抽中重抽分支上（新宇宙下首发即卡 21 行）改为重抽+尝试上限；
  每件保底 2 条→ 1 条（89 件×2=178 > n=140）。既有四文件与 2,028 件恒等式
  零扰动（diff 仅 rules/typing-*/manifest.phase4_typing），check_drug_corpus /
  check_drug_lean 全绿。双推不开 PR。

- feat(corpus): 语料对齐家族 STANDARDS 0.1（item 97，2026-12-14）——仓根新增
  `formalisation.json`（jurisdiction CN，scope statutes/regulations 按实际，
  sources 1,970 件逐件映射自 documents.jsonl provenance 字段，levels
  structure+references 不虚报 rules，prover 与 lean-toolchain 同源互校）。
  五族故障映射单一事实源 `checks/fault-family-mapping.json`：errors-01 十二错
  7 条映射（reference/numbering/wording/outdated，自有 kind E001/S001–S004/
  draftStatus 保留归族）+ 5 条单列未映射（采集类 3 + 非故障类 2）；basis 三档
  （proved 内核 decide / mechanical 门禁脚本 / reading 人工，reading 永不
  proved）。产出 `results/faults.{csv,jsonl}` 3,665 行 + `summary.json`
  （reference×proved 2,151 / reference×mechanical 946 / numbering×proved 313 /
  outdated×mechanical 147 / wording×reading 1），生成器
  `scripts/build_standards_outputs.py` 可复跑不手改语料。精度：分层抽样
  （seed 97）403 条核对 403 right，精度 1.000，Wilson 95% [0.991, 1.000]；
  召回：`scripts/test_recall_seeded.py` 埋错各 kind 捕获率 danglingRef 2/2、
  duplicateDesignation 1/1、figureSlip 0/1（语义盲区如实报）+ 负控制 4/4 内核
  全拒。取源钉死：`scripts/reconcile_sources.py` 一次性对账，台账命中 35 /
  缺口 1,936 件按层级列出（checks/source-reconciliation.json）。门禁
  `check_drug_corpus.py` 扩展第七段：映射表在位/台账全覆盖/family×basis 合法性
  （映射表里没有的不放行）/summary 恒等/checked-sample 恒等/formalisation 必填
  字段与 prover 同源/对账台账自洽；全绿。文档 `docs/standards-alignment.md`
  已映射/未映射/缺口三段 + 信任基线（v4.36.0，无 native_decide/sorry，三定理
  axioms=[propext, Classical.choice, Quot.sound]）。双推不开 PR。

- feat(corpus): 议案 lint 推广（item 96，2026-12-14）——`scripts/lint_regulation_draft.py`
  从单一草案（2022 实施条例征求意见稿）泛化为 spec 驱动的模板：输入＝任意
  议案/修订草案（doc/docx 经 textutil 转 txt 留证）+ 目标现行法结构化语料，
  置换/追加/删除/引法指示编译为锚点集合，产缺口清单 JSON+MD 双档；既有纪律
  保留（spec 即版本锚，text_sha256 不符即强错误整体重跑不增量；机器只证不裁，
  裸条号/置换对应列未处置-人工）。固定回归例＝实施条例 2022 征求意见稿：结论
  与现报告一致（181 锚点 100%、十缺口 8 绿 2 slips 强错误 0，引法 36 处零悬空，
  台账族 E001 23 处按 C-010 记法处置），进 AGENTS.md 验证清单。试运行两件
  （NMPA 征求意见栏实采）：①《医疗器械网络销售监督管理办法（修订草案征求
  意见）》（2026-07-27，FGWJ-2026-10066，目标 gz-18aeb9aa13e7 50 条锚点全
  存在）：64 条连续、引法零悬空，6 绿 3 slips（条头无 tag 64 处 + 置换对应 50
  条待人工抽样），G9/G10 无桥接/台账如实标略；②《〈药品生产质量管理规范
  （2010年修订）〉中药饮片附录（征求意见稿）》（2026-09-01，FGWJ-2026-10072，
  目标 gz-849442b3ec21 313 条锚点全存在）：62 条全带 tag、零裸条号，8 绿 1 slip
  （置换对应待人工）；另修正回归例报告头部 `%s` 未格式化缺陷。双推不
  开 PR。

- fix(corpus): 小挂账逐项销项批（2026-12-14，item 94 第三块，C-013）
  ——report-07 挂账 17 处逐项处置：ydcdei 在库 43 件转载短正文件对账
  34 件销项记对应存量码、9 件原文语料外挂账待补（nmpa 反爬待 neo）；
  清单语料外 6 件逐件判（5 件解读资讯如实销项、年度报告 1 件挂账）；
  甘肃 gs_09 表格件如实销项；器审长三角 63 件资讯如实销项。纯台账
  销项批，语料零变更。

- feat(corpus): 药监法规·待采补采批（2026-12-14，item 94 第二块，C-012）
  ——归属修正后待采面 2,784 处 / 246 法按件数优先补采：flk 检索 API +
  官方 docx 通道新收 57 法（法律 38 / 行政法规 16 / 地方法规 3，bcfl 码系，
  层级照录），语料 1,971→2,028 件 / 19,342 条 / 7,523 xrefs 恒等；另
  语料内同名闭合 20 法（84 号令换行伪影等 48 处，不另采）。待采
  2,784→1,057 处、索引 621→342；挂账 169 法 / 880 处如实记台账不硬凑。
  回归门基线重算（新旧并排见 triage-baseline *_prev）；Lean 2,028 分片
  × 3 定理全证。新增 scripts/collect_item94_laws.py（限速 + 退避重试）。

- fix(corpus): 药监法规·挂账清零归属修正批（2026-12-14，item 94 第一块，
  C-011）——intra-dangling 1,346 处分族处置：陕西标准清单/裁量表 表体裸条号
  按发文语境归属修正（1,772 处）、资讯解读件单法归属（67 处）、细则/规程
  章条标题序号指涉销项（105 处）、《条例》《规则》短形实名化（112 处）；
  通用名待采 776 处实名化（442 规范性文件/242 通知/38 公告/54 条例）；
  短形法名 17 处 title_resolved 特定化；如实挂账 15 处。回归门基线重算
  （S001 1355→16、待采索引 468→621，新旧并排见 triage-baseline *_prev）；
  新增 scripts/close_item94_xrefs.py 与 checks/report-08.md（门禁第 5 段）。
  另：scripts/__pycache__ 两个 .pyc 出库 + .gitignore 忽略。

- feat(corpus): 药监法规阶段四·规则类型化（item 95，2026-12-14）——
  A 层 35 件（2 法律 + 5 行政法规 + 28 部门规章）逐条 2,673 条 1:1 四类
  规则层 rules.jsonl：义务 1,847 / 许可 146 / 定义 60 / 罚则 252，另
  如实登记非规则 368（政策宣示/职权配置/施行废止等九类理由）。机器
  起草＝规则模式 2,196 条（款级信号，首段主导）+ LLM 判读 477 条
  （无信号条文逐条）；独立二读＝异家族复核人（opencode/Qwen4-35B，
  复核人≠起草者，codex 未装回退）分层抽样 140 条（35 件全覆盖、
  五类型各≥10、seed 可复现），行级字段错率 9.3%（类型分歧 2.9% /
  片段 7.9% / 依据 2.1%，分项可复算），高于加拿大 CWB 试点 5.2% 的
  主因是片段忠实口径更严（逐字子串）；止损线未触发（140 行 ≪ 手标
  一半 1,336 行）。既有四文件零改动，manifest 只加 phase4_typing 新增段，
  恒等式门禁不破；新增独立门禁 check_rules_typing.py 不改既有段。范围
  声明：类型化是「起草+二读」判断层，非 kernel 证明层。分支
  phase4-rule-typing，双推不开 PR。report-08 并排 140 行在位。

- feat(corpus): 药监法规·分中心全量批次（2026-12-14，主人补拍板 7 家区域
  分中心全覆盖，C-010）——已入库的长三角/大湾区 4 家按官网与 NMPA 子页
  扩到全量（药审长三角 146 / 器审长三角 748 / 药品大湾区 330 / 器审
  大湾区 20 件），京津冀/华中/西南对照子页清单核全量（独发 14 件 +
  三家联合件 7 件）；新收 1,265 件，语料 706→1,971 件 / 15,322 条 /
  7,523 xrefs。取源：官网详情页 curl 实采，分页清单 ydcmdei 可 curl、
  gbacdei/ydcdei 走 neo 渲染，NMPA 旧页 JS 挑战逐页渲染；指导原则
  附件全文（.doc/.docx/.pdf）离线解析并入。回归门基线重算（E001
  23→0 记法变化非销项，新旧并排见 CORRECTIONS C-010）；挂账 17 处 +
  审评资讯 63 件资讯类如实记录。另：双推补账（origin + github），
  后续提交照旧双推。

- feat(corpus): 药监法规补量阶段四——item 88 两步（2026-12-14）——
  ① 31 省覆盖收口：甘肃 10 件补采（唯一零覆盖省）+ 26 省扩量每省 ≥10 件
  （甘/津/疆/川 4 省清单反爬走 BrowserOS neo）+ 直属缺口 24 家逐项处置
  （三分中心 + 8 家单位新收 12 件，4 家记「无公开发文」）；② 办事流程级
  扩展：程序性文件新 level 档「办事指南/流程文件」70 件入库，
  check_drug_corpus 新增 ALLOWED_DOC_LEVELS 允许集合。语料 469→706 件 /
  9,831 条 / 7,148 xrefs；回归门基线重算（*_prev 改轮次数组，历史不覆盖，
  见 CORRECTIONS C-009 与 triage-baseline.json）；新增 checks/report-07.md
  台账（门禁第 5 段）；Lean 706 分片 × 3 定理全证；挂账 46 处如实。
  分支 phase2-supplement-volume，main 不动。

- docs(corpus): 药监法规 Lean 化·阶段三 3-3 精度重验过关（2026-12-11）——
  `checks/sampling-report-3-3-reverify.json`：操作者修完五族后异上下文重验，
  同 seed 同分层换批重抽 129 条，两轴精度 **100% ≥ 95% 过关**（raw 照录轴
  129/129 逐字命中）；补充：上轮 24 失分点 24/24 修复、全库 855 扫描零真
  异常；定点三项（条例 81-85 悬空 / 短形法名 9 处 / G6・G8 记录）全部成立，
  附 1 处 #3 构成记法微差挂报。CORRECTIONS 复核节二次补签，语料零改动。

- docs(corpus): 药监法规 Lean 化·阶段三 3-5 缺口清单两件人工判定（2026-12-11）——
  `checks/regulation-draft-lint-manual-review.md`：G6 裸条号销项（草案 128 条
  tag【第一百二十四条细化】归属＝《药品管理法》124 条，三排除+正面命中：
  药管法 124 条一款（四）（五）项与草案 128 条两项定义逐项对应）；G8 置换
  映射抽样销项（40/80=50% 按十章节分层，seed 20261211，逐条三档判定：置换
  一致 16 / 错位人工定位 8 / 无直接置换归因 16，人工判定一致性 40/40，机器
  候选 top-1 命中 40% 挂 3-3 同源处置）。复核人＝异上下文复核 worker，
  语料与脚本零改动。

- docs(corpus): 药监法规 Lean 化·阶段三 3-4 复核节补签（2026-12-11）——
  CORRECTIONS.md #1/#2 异上下文复读复核（复核人＝阶段三异上下文复核 worker，
  ≠ 3-1/3-2 操作者）：两条修正新旧并排数字逐条重算属实（855 恒等式、
  80 vs 84 差额记法如实）；附带发现 #1 处置行「README 已改」未落实挂报。

- feat(corpus): 药监法规 Lean 化·阶段三 3-3 精度抽样（2026-12-11）——
  `checks/sampling-report-3-3.json`：855 条按 层级×来源站 分层随机抽 129 条
  （15.1%，seed 20261210）逐条对照原文判定；合并精度 81.4% < 95% 门槛
  退回（归属轴 100%、raw 照录轴失分 24 条：本法族统一改写 18 + 并称拆分
  合成 6）；错模式清单 5 族（含全库计数：壳伪影 465 / 陈旧 target_exists 290 /
  档位错标 55 / 短形法名 28 / 本法族 188），本批不修。
- feat(corpus): 药监法规 Lean 化·阶段二 挂账清理批次 + 阶段三合入吸收（2026-12-10）——
  合入 `origin/design-lean-phase-3`（CHANGELOG 并集、CORRECTIONS 双台账并排）；
  吸收阶段三建议 3/4 项：README 三处（xref 状态 7 档、复跑入口 3 行、已知边界
  悬空 5 处）、回归门基线重算（新旧并排存 `*_prev` 节）、门禁统一（check_drug_corpus
  通过后串跑 check_drug_lean）；挂账清理新收 5 件（福建④ 广东④ 药典委 中检院
  长三角药品分中心），语料 464→469 件 / 8,334 条 / 3,931 xrefs；回归门基线
  faults/pending/shards 重算入台账；Lean 469 分片 × 3 定理全证；顺带修 4 处
  （gd 裁量日期 2023-12-25 镜像核实、空标题推定、4d 日期拼接、硬编码件数），
  修正记录 CORRECTIONS C-008 + checks/report-06。
- feat(corpus): 药监法规 Lean 化·阶段三 3-5 实施条例修订草案 lint（2026-12-10）——
  《药品管理法实施条例（修订草案征求意见稿）》（NMPA 综合司 2022-05-09，
  FGWJ-2022-10066）锚点验实 100%：181 条条号连续无缺无重全部带 tag，引法
  36 处（含同句枚举续接）全验实零悬空，2002 条例 80 条锚点全存在且有效性
  与草案预期一致；十缺口清单（OpenCourt 模式）`checks/regulation-draft-lint-
  report.md` 强错误 0 / slips 2（tag 裸条号 1 + 置换对应 80 条待人工抽样）；
  草案未施行（2026 第四次修订 89 条沿革取代）与 E001 23 错位点显式处置在案；
  脚本 `scripts/lint_regulation_draft.py` 按草案版本号锚定整体重跑不增量，
  原件 .doc 与逐字文本留证 `checks/regulation-draft-2022-05-09.{doc,txt}`。

- docs: 药监法规 Lean 化·阶段三设计稿（item 32，主人 2026-12-10 拍板开工）——
  五条吸收落点（位置式证明/fault 分族回归门/≥95% 人工精度门槛/CORRECTIONS
  公开修正/议案 lint 锚点验实）、五步实施顺序与验收、与阶段二三项接口契约、
  范围声明「Lean 只保证参照图自洽，不保证抽取忠实」。

- feat(corpus): 药监法规 Lean 化·阶段三 3-2 fault 分族 + 回归门（2026-12-10）——
  首轮 12 错分四族入 `checks/triage-baseline.json`（F-版本重排/F-文本层缺失/
  F-表格归属/F-合并文，计数与生成器重算同源互验）；门禁 `scripts/check_drug_lean.py`
  独立入口（台账/修正记录在位 + 回归门对基线 + `lake build` 72×3 定理全证；
  缺工具链报缺失+指引不静默跳过；与阶段二共用的 check_drug_corpus.py 零改动）；
  seeded 埋错测试 3 例 `scripts/test_seeded_faults.py`（删条→回归门红、改声明
  清单→定理一红、去后缀→定理三红）；CORRECTIONS.md 首版两条新旧并排（xref 状态
  8 档→7 档；report-01 829 归属→824+5 悬空），复核节占位待异上下文复读补签。

- feat(corpus): 药监法规 Lean 化·阶段三 3-1 位置式引用证明最小闭环（2026-12-10）——
  `scripts/gen_lean_corpus.py` 消费阶段一三 jsonl，生成 72 个自包含 Lean 模块
  （`corpus/drug-reg-lean/lean/`，lean-toolchain v4.36.0 + lakefile），每件三定理
  danglingInternal/externalIndex/designationsUnique 全 `by decide` 可证，无 sorry、
  无自定义 axiom；位置式查找（引用携带目标条序表下标，内核查表+串比较，悬空引用
  附兜底扫描）、外部参照只嵌被引条目 154 条（体积控制）；fault 清单＝E001 版本
  错位 23 + S001 表格归属悬空 24，待采 198（S004×191 + S002×7）＝阶段二 8 错的
  可证子集不多不少；随查新发现：条例 2002 语料 80 条 vs 施行文本 84 条 4 条差额
  待核（CORRECTIONS.md #2）。

- feat(corpus): 药监法规 Lean 化·阶段二 ⑤ 收口（2026-12-10）——
  README 更新至 464 件/226 万字/8323 条/3930 xrefs，写入范围声明「Lean 只
  保证参照图自洽，不保证抽取忠实」与挂账总账（② 6 件 + ③ 16 家 + 归属遗留
  128 处）；门禁扩展第 6 组：直属单位/CDE 件 version_chain 在位、省级文件
  source_url 域名、README 范围声明、CORRECTIONS ≥7 条；report-01…05 与
  CORRECTIONS 全部在位；全量门禁绿后双推。阶段二①—⑤ 收口。

- feat(corpus): 药监法规 Lean 化·阶段二 ④ 实施条例修订草案 lint 首跑（2026-12-10）——
  新增 scripts/lint_drug_corpus.py 四检：A 编号序（强错误 0）、B 锚点验实
  （目标条存在且唯一，验实失败 128 处均为 slips 级归属遗留/待判，合并文
  设计内重复 74 处不计）、C 条号传导（错位 0，2026 条例 13 处引 2019 法主题
  并排表供双读）、D 新旧并排（2002/2026 双版本在库）；归属修正规则「2002 无
  此条号而 2026 有 → 改指 2026」落地 20 处（CORRECTIONS C-007）。报告
  checks/report-05.md，门禁扩展后全绿，双推。

- feat(corpus): 药监法规 Lean 化·阶段二 ③ 直属单位全量首批 + C 层版本监测（2026-12-10）——
  24 家直属单位收 7 家 17 件（新 level 直属单位文件，doc_id 前缀 tz-）：核查中心 3、
  评价中心 4、药审中心 4、器审中心 3（含 2 件附件 doc 标准表离线解析）、大湾区药品
  分中心 2、器械长三角分中心 1；每件登记 version_chain，阶段一 CDE 20 件同步补登记；
  16 家挂账（药典委/中检院/执业药师中心等，线索见 checks/report-04.md）。语料
  447→464 件/8323 条，门禁扩展 report-03/04 在位后全绿，双推。

- feat(corpus): 药监法规 Lean 化·阶段二 ② 31 省铺开（2026-12-10）——
  26 省 × 4 件（规范性文件/许可细则/裁量基准/受理监管专项）+ 苏粤裁量
  基准补 2 件，收 100 件/挂账 6 件（贵州② 安徽② 新疆③④ 福建④ 广东④）；
  语料 347→447 件/8298 条/xrefs 3930，逐件登记省局官网 URL 与取源方式
  （curl 直采 + 江西 3 件附件直链离线解析），归属遗留 88 处随 ④ lint 批处；
  新增 checks/report-03.md，门禁全绿后双推。

- feat(corpus): 药监法规 Lean 化·阶段二 ① 遗留五项清账（2026-12-10）——
  语料 72→347 件：三件行政法规补采（器审 276 号令 107 条/麻精 442 号令
  90 条/化妆品 727 号令 80 条，flk 官方 docx 原文），浙江炮制规范 272 品种
  docx 展开，CDE 2 件扫描版经 mineru OCR 全文替换（E-002 闭合），进口办法
  文号补录（S-005），裁量基准附件 26 处悬空引用经近邻法名归属全部处置
  （悬空清零）+ 465 处引用格式叠字修复；新增 checks/report-02.md 与
  CORRECTIONS.md 公开修正台账（C-001…C-006，逐条复核署名），构建器与
  门禁同步扩展，全量门禁绿后双推。

- feat(corpus): 药监法规 Lean 化·阶段一语料层 `corpus/drug-reg-lean/`（2026-12-10）——
  72 件/84.7 万字/2,927 条+317 节/855 处交叉引用：2 法（药管法 2019、
  疫苗法 2019）+ 2 条例（实施条例 2002/2026 双版本）+ 28 部门规章 +
  20 件 CDE 指导原则（17 件挂征求意见稿）+ 苏粤鲁川浙五省 20 件；统一
  条/款/目编号（款位置序、项原文标记）、逐件溯源（来源 URL+采集日+方式）、
  五类引用模式八档状态；首轮四通道检查 12 条错误（强错误 2：条例 2002 旧法
  编号 23 处错位风险、CDE 扫描 2 件待 OCR；slips 10 已处置 4）；同包
  `scripts/build_drug_corpus.py` 可复跑 + `scripts/check_drug_corpus.py` 校验
  门禁全绿（manifest 恒等式/唯一性与序/引用归属）。
- feat(nmpa): nbmgzh samr 外链 a 案实斡，43 件全入库（2026-12-09）——
  栏目级 host 白名单（ParseNMPAListExtract 加 section 参）+ samr 详情页
  异构解析 parseNMPASAMRDetail（散落 <p> 元素、gzpub 自署机关照录）+
  同包门禁；43 = 5 新增 + 38 同题异键（对账预判吻合），台账 251,211，
  8 件真缺 8/8 闭合（§7.4）。

- fix(ingest): NMPA 标题脏 HTML 清洗 + nbmgzh 自建 3 件补齐首跑（2026-12-08）——
  站内 <title> 自带转义标签致名称脏入库，parseNMPADetail 先解实体再剥标签
  + 同包测试；2 行脏名删旧重入；nbmgzh 栏目码首采首入 0 失败（台账
  251,168），8 件真缺剩 5 件 samr 外链待拍板（§7.3）。环境：neo 带
  --proxy-bypass-list 重启精准旁路 nmpa（TW 节点堵中国站）。

- feat(cmd): openlaw-coverage 台账覆盖报表（2026-12-08，吸收自
  lexifina/global-law 生成式台账，决策记录 docs/upstream-lexifina.md）——
  只读主库生成逐层级 coverage.csv（条目/未关联/待复核/已复核确认/驳回/
  缺公布日期/缺机关/机关数/日期范围），双恒等式内置核对；键式口径如实：
  精确键（新通道）+ 版本后缀前缀键（flk/JP 批量）+ 未关联（govcn 双侧
  各自键）；实库首跑 251,165 闭合、留证侧孤儿 5,250 单列；同包测试 4 个；
  性能定案 Go 侧两遍 + 排序二分（SQL 相关子查询 600 秒不返回）。

- docs(sources): TW 机关轴多出口判别 + TW 节点复测收口（2026-12-07）——
  洛杉矶对照坐实 glrs 专属封锁；TW 节点下 443 仍黑洞、80 恒 503 空体，
  程序化访问全拒；Wayback 旁证通道已验通（7,837 URL 存档，主体停
  2019）；三案待拍板（sources-tw §7.6-6）。

- fix(browser): NMPA 分页 0 偏移修正 + nbmgzh 差额对账（2026-12-07）——
  分页控件实查「2→index_1.html」，`nmpaPageURL` 此前 1 偏移致 0 偏移第 1 页
  从未被访问（ggtg 实漏 20 件、nbmgzh 漏 2007 件）；改 index_(N-1) + 专项
  门禁。补件 25 件 0 失败入库 19（台账 251,165，公告通告 24,792 全
  pending）；nbmgzh 对账 46 件 = 库内 38 + 真缺 8（现行 6 + 已废止 2，非
  估的 ≈30 差额），栏目码 nbmgzh 入表待采（§7）。

- feat(store): schema v23 VN 十四级 + VN 未知类型 2,302 件入库（2026-12-07，
  用户拍板「可以扩表」）——2,314 件逐类实查 17 类 code，parentCode 多 null
  按自署名逐项对应：同称归既有级 2 类（LVBM-CV→VN公函、LVB-VBLQ→VN行政
  文书），异称新设十四级（敕令/令/规划/联合决议/协定/汇编文本/公约/其它
  文书/通知/部际通报/敕律/议定书/备忘录/协议），自署「未定」5 件留人工；
  实跑恒等式 163,079 相符，台账 251,146，新级全落位全 pending（§7.9）。

- docs(sources): TW 机关轴 glrs.moi.gov.tw 代理出口复测（2026-12-06）——
  代理出口对照正常但站点仍拒：443 读 ClientHello 即断（curl/openssl/带
  指纹 headless Chrome 一致，排除指纹过滤），80 口源站 503 空体；属出口
  IP/地域级封锁，robots 预检仍不可行，挂起待换出口复测或拍板（§7.6-5）。

- chore(data): ggtg 全量采集收口与 24,732 件入库（2026-12-06）——清单
  26,238 = 复用 18,500 + 新采 7,738 零失败；399 件历史 404 复跑全部
  恢复照采、7 件探测误报件照采；59 对 slug 碰撞 → 26,179 留证；恒等式
  26,179 = 24,732 + 1,013 跳过 + 434 失败（容器缺失/过短，2016–2019
  归档段为主，转人工）；台账 248,844，公告通告 24,773 全 pending；
  sources-nmpa §5.2 同步。
- fix(ingest): VN 详情页响应上限 vnPageMaxBytes 32MiB→128MiB——实采 163,073 件中
  6 件超 32MiB 被拒（158714/155207/185731/186826/185618/156173；大附件通报/
  VBHN 合并文本，§7.6 8MiB→32MiB 先例同类），2026-12-06 用户拍板提高上限；
  护栏语义保留（超限仍失败不截断）。重跑自动补采 6 件全落盘（留证 gz
  1.0–3.0MB，清单 163,079 收口）；实入库 2 件（158714 VN政令/中央、
  186826 VN决议/地方河内，均 pending）、4 件新空壳留人工，台账 224,112；
  sources-vn §7.8 同步。
- fix(browser): NMPA 详情探测改**主内容容器优先**——详情页 div.wenzhang / 列表页
  div.yp-child-list 有实义内容即判 clean，容器缺失才退回渲染文本特征，且
  403/404 要求数字边界。实盘教训：ggtg 7 件「WAF/404 失败」全是误报——注册证号
  「国药准字HJ20140362」等正文数字串命中旧特征，5 连误报触发熔断把整批
  误停成「站点封锁」（浏览器实访 7 件均为正常详情页，站点并未封锁）；
  冷却 48 小时后重试仍同点熔断才暴露。修复后 7 件照采、ggtg 余约 7.3k 件
  恢复续采；新例 TestNMPAHarvestPollutedPageNotFalsePositive 锁住语义；
  sources-nmpa §5.1 同步三调。
- fix(browser): NMPA 详情探测分 waf（403/安全验证）/ dead（404 已删页）两态——
  实盘熔断区实为 2011–2019 归档段整批 404（浏览器实访坐实 HTTP 404，站点
  正常响应）：dead 逐件记失败转人工、不计封锁熔断；waf 仍连续 5 件停批。
  原单态把删页堆误判站点封锁，ggtg 余约 7.3k 件因此未推；新例
  TestNMPAHarvestDeadNoBreaker 锁住语义；sources-nmpa §5.1 同步。
- fix(browser): NMPA 详情采集 WAF 处置改为**单件 fail-closed + 连续熔断**——
  实盘 ggtg 单个污染件（恒返 WAF/错误页的 URL）反复堵死 2.6 万件续采：
  原「首件即停整批」改为该件记失败转人工、本程不重试该件、后续照限速
  继续；**连续**命中 5 件按站点级封锁整批停（Partial 如实）。真实链路
  复跑验证越过污染件续采；测试换为单件继续 + 熔断两例。
- docs(sources): NMPA 公告通告 ggtg 全收拍板（2026-12-02 用户确认，原为
  推定）——非规范类公文按如实展示纪律标注、不冒充规范不排除不裁决；
  同日启动分批实采（清单浏览 → 详情留证，跨会话续采，中断 partial
  如实标注；sources-nmpa §4/§5.1 同步）。
- chore(data): 数据目录整体迁出至姊妹仓库 OpenLawData——OpenLaw/data 改为指向
  ../OpenLawData 的软链接（CLI 默认 -data data 与 OPENLAW_DATA 均透明兼容，代码
  零改动）；台账库/语料正文/留证/溯源约 19G 入数据仓库 git，52G 历史整库备份与
  运行日志留目录不入 git；本仓库删除 data/ 目录骨架（.gitkeep）并改 .gitignore
  /data。迁移前收口：VN 采集器停机（可续采）、WAL checkpoint 合入主库后经软链接
  验证台账行数一致。接线与目录约定见 OpenLawData/README.md。
- feat(ingest): NMPA 通道实装（国家药监局 nmpa.gov.cn，全生命周期拍板
  §4/通道方案 §5.1）——browser/nmpa.go 八栏目清单浏览（静态分页
  index_N.html 直开、location.href 硬核验、WAF 特征页 fail-fast、限速
  ≥2s）+ 详情 outerHTML 分块 gzip 留证 `incoming/nmpa/<栏目>/<slug>.html.gz`；
  ingest/nmpa.go 离线解析入库（栏目自署层级照 v22 四值、主题分类自署优先、
  日期三级回退+生效日 inferred 标注、已废止照录不收编、层级/日期缺失
  fail-closed 转人工，入库一律 pending；law_id=doc_id=`nmpa_<slug>`）；
  cmd/openlaw-nmpa 薄壳（-list/-harvest/-ingest/-dry-run）。真实链路实跑：
  zhqyj 清单 20 条落盘、详情新采 4 失败 0、台账恒等式 files=4=入库 4。
  修复详情回传截断根因（evaluate_in_page 默认内联约 15000 字节）：握手
  探测脚本工具 inputSchema.maxChars 并显式请求 150000，分块降 32768
  UTF-16 单元 + 解析失败同偏移半块自适应回退（下限 4096，到底如实报错）；
  browseros.go 兼容 evaluate/evaluate_in_page 两形态。新增测试 browser/
  ingest 两包共 27 个全绿（含分块拼回字节相等、自适应回退、WAF 中断
  partial、限速下限）。ggtg
  公告通告全量未采（全收为推定，实采前待用户确认）；datasearch 维持不采。
- feat(store): schema **v22**——law.effect_level 加法式扩 CN 四值 规范性文件/
  公告通告/政策解读/征求意见稿（NMPA 全生命周期拍板 2026-12-02，十二步重建
  law 照 v15–v21 先例，迁移前自动备份；SchemaMin 不变）。四值入
  DeriveJurisdiction → CN 与 nationalEffectLevels 护栏（中央机关栏目自署，
  不进地域列；公文不另设，面包屑自署即规范性文件）。新增
  TestMigrateV21ToV22 降级构造迁移测试与 TestDeriveJurisdictionNMPA 护栏
  测试；真实库迁移已实跑（meta 留痕 from=21→to=22，备份
  openlaw-v21-20261202T080722Z.db）。NMPA 拍板与通道方案落账
  sources-nmpa §4/§5：已废止也收、征求意见也收（v14 沿革组关联正式版）、
  政策解读也收；datasearch 数据服务库不采暂不动；公告通告全收为推定
  待确认。通道代码（BrowserOS list runner）体量另轮；本轮未采一件。
- docs(sources): NMPA 来源实查入档（用户指定 URL，真实浏览器）——
  法律/行政法规/部门规章已覆盖；缺口=行政规范性文件≈100 件（CN 层级枚举
  无此档）+公文≈3,100+公告通告≈2.6 万条多非规范+解读/数据服务范围外；
  robots.txt 实返 403（WAF）程序化路径 fail-closed，适用 govlist BrowserOS
  先例；nbmgzh 与库内药监令差额待对账；四项待拍板 sources-nmpa §4，
  未动代码未采一件。
- feat(ingest): VN CThi 归级——实查源页 docType 自署 name「Chỉ thị」/
  parentCode「VBQPPL」与既有级 VN指示（CT）同源，照 §7.5 归既有级先例在
  VNEffectLevels 加 code 映射一行，枚举值已存无需 schema 重建（用户拍板
  「照 v20 先例加法扩枚举」，v20 实为无同级才设新级，已如实记录差异）；
  映射表规模测试同步。实装台账：pages 4,360=新入库 153+既有 4,113+转人工
  88+未定型 6 恒等式相符，CThi 48 件全部入库，库内 vn 终态 4,266；新小块
  变体 L-CTN/LVBM-TTLB/NQLT 共 6 件照登留人工（sources-vn §7.7）。另 TW
  data.gov.tw a 案逐个开验收口：法务部资讯处目录无行政規則/地方法規带
  pcode 批量清单，转 b 案预实查：glrs.moi.gov.tw 本机直连拒绝需代理出口
  复测（sources-tw §7.6）。
- docs(sources): CrossGov 子通道三轮实查订正（BrowserOS neo 真实浏览器人工浏览，
  无程序化抓取）——CrossGov.aspx 结果页为按机关计数的关键词全文命中清单，
  链接指向各机关法规共用系统及 StockPage 缓存副本，非 pcode/LawAll 详情面；
  中央法规浏览自署不含行政規則、综合查询无行政規則/地方法規枚举轴、
  LawSearchLocal.aspx 实开为系统讯息页；LawData 权威声明库内含行政規則/
  地方法規而站内无 pcode 清单面；data.gov.tw 法务部出版者数据集以统计/简介类
  为主未见 pcode 批量清单——清单面定案待拍板（sources-tw §7.6 三轮）。另 VN
  采加入库续批：pages 3,611 = 新入库 124 + 既有 3,363 + failed 77 + 待定型 48
  恒等式相符，库内 vn 终态 3,564；skip_unknown_type 全部为 docType.code CThi
  新变体，按「成规模新变体先问再扩映射」整批留人工待拍板（sources-vn §7.7）。
- docs(sources): CrossGov 子通道二轮实查订正——swagger v1 实拉仅 Ch/En×Law/Order
  四端点，无 CrossGov 供给；robots.txt 全站 Disallow，CrossGov.aspx 在禁爬区而
  详情页 LawAll.aspx 在 Allow 区；通道缺口定案为 pcode 清单+层级 manifest，照
  Y 系列先例走真实浏览器人工枚举（本会话浏览器通道未连接，人工环节挂起），
  代码未动（sources-tw §7.6）。另 VN 采加入库续批：新入库 688（库内 vn 2,953），
  failed 47（空壳瞬时态）与新地方切片 skip_unknown_type 15 按「判不了的先留着」
  转人工。
- feat(store): schema v21——law_version 时效 CHECK 放宽为 expire_date >= effective_date，
  允许同日零区间 [X,X)（用户拍板 A 案 2026-12-02：同日废止「废止时间落到条上」，
  零区间如实入库，sources-tw.md §7.6 / sources-vn.md §8）。十二步重建照 v15–v20 先例、
  迁移前自动备份，v20→v21 迁移测试照先例；真实库迁移实跑（备份
  openlaw-v20-20261202T061234Z.db，law 62,111 行零失真，异常区间 0）。入库侧：
  importer 拒失效早于生效、同日放行（通道层自行把关）；TW 废止分支同日→零区间
  入库 notes 如实披露，早于仍 fail-closed；sdk EffectStatus 零区间无关系佐证→UNKNOWN
  待人工，绝不渲染现行有效。实跑：TW 重放入库新入库 3,353（库内 TW 终态 14,449，
  零区间行 3,353，台账 11,818 恒等式对账相符）；VN 同日批次新入库 735（库内 vn 2,265）。
- docs(sources): 2026-12-02 用户拍板四项落账——① TW 同日废止 3,410 条废止时间
  落到条文记录（页面原文照录，不建「沿革」新解析面；law 级零区间表示待细则
  确认后落地，落地前队列维持现状）；② TW 行政規則/地方法規开 CrossGov 子通道
  （实查 CrossGov.aspx：检索词必填、无空词全量枚举口，通道实施前先定机关轴
  枚举方案，本轮未动代码）；③ VN 出典口径：无显式开放许可证声明不阻断入库，
  按「机关原文 + URL + 文号原文」固定出典式如实登载（入库侧已具备）；
  ④ VN/TW 机器判不了队列（VN 32 件、TW fail-closed 4,105 中未拍板项）先留着。
  VN 全量采集 `-harvest=all` 已后台续跑。详见 sources-tw.md §7.6/§8、
  sources-vn.md §8、tasks-opencourt-bridge.md 阶段进展。
- feat(vn): VN 法域通道骨架（schema v19，用户拍板 2026-11-30：都收，无协议
  拒绝的都可采；层级按来源 docType.code 自行归类）——effect_level 新增 VN 十二级
  带前缀技术标识；解析器 `openlaw-parse/vn-0.1`（parse/vn.go，RSC initialDoc 主源 +
  ld+json 兜底，两源皆缺 fail-closed）；采集通道 ingest/vn.go（robots 前置
  fail-closed、≥2s 限速地板、主机锁死、gzip 原字节留证）+ CLI `openlaw-vn`
  （-harvest 联网须显式触发 / -ingest 全程离线）。实数：试采入库 68 法 pending
  （VN政令 31、VN通报 37）；收口轮见下条 fix(parse) 与 docs/sources-vn.md。
- feat(vn): schema v20——effect_level 扩展 VN行政文书一级；来源 code 变体实查归级
  （docs/sources-vn.md §7.5）：Lu→VN法律、TTLT_TW→VN联合通报（均自署名即既有级
  同名，仅扩映射）；VBHC（docGroup/parentCode VBHC，来源自置非规范文件树）按
  来源自行归类设 VN行政文书（TW行政規則 v15 先例同口径，不进地域列）；十二步
  重建同 v15–v19、迁移前自动备份，v19→v20 迁移测试照先例。重跑 unknown 清零，
  库内 vn 升至 954 法。
- fix(ingest): vbpl.vn 详情页响应上限 8MiB→32MiB——实采命中 5 件 >8MiB 真实页
  （大附件通报/VBHN 合并文本，import_log 逐件留痕），原上限误拒；护栏语义不变
  （超限仍失败不截断）。空壳页（initialDoc:null 瞬时态）旧留证改名挪出通配，
  重跑自动重采；实网复测 110644 已正常出数。license 实查：无显式开放许可证
  声明，站方自署司法部运行国家库，如实登载待拍板（sources-vn §7.6/§8）。
- fix(parse): vbpl.vn 正文丢失修复（`openlaw-parse/vn-0.1` → `vn-0.2`）——实页
  documentContent 为对象包装 `{"id":…,"content":"$2b"}`，content 值是 flight
  行引用 `$<hex>`（非 `$L<n>`）；vn-0.1 只认字符串形态致正文全部 absent 走
  全文兜底（入库 378 法均为片段垃圾）。vn-0.2 对象解包 + 行引用按唯一
  prov-article chunk 解引用（rowref，歧义/落空仍 absent 不猜）；唯一定位扫描
  改结构正则以覆盖多 class 形态 `class="MsoNormal prov-article"`（179776 实查）。
  重灌：删 vn-0.1 机器 pending 行 378 部重跑，库内 vn 终态 586 法 / 10,125 条
  全 vn-0.2 全 pending；全文即一节 378→15（余均无条文结构纯行政文书）；
  真实页 7251/132189/179776 → rowref:13、14/7/9 条。细则 docs/sources-vn.md §7.3。
- feat(tw): TW 层级 manifest（来源站官方批量 dump）与层级改标——来源站页脚
  自署批量 API（`/api/Ch/Law/json`、`/api/Ch/Order/json`，zip 内 ChLaw/ChOrder.json
  逐件自署 LawLevel，实查 2026-12-01）为层级唯一裁决源：`ingest/twlevel.go`
  `LoadTWLevelManifest`（流式扫 dump、BOM 剥离、表外 LawLevel fail-closed）与
  `RunTWRelabel`（只动 pending 行、逐行 import_log 留痕、幂等）；`ingest/twbulk.go`
  `FetchBulkAPI`（-fetchapi：zip+json 幂等复用、≥2s 限速、robots 明示供给例外
  如实登记）；`-ingest` 主循环 manifest 优先裁决，面包屑规则降为 manifest
  缺失退路并在 provenance 如实标注（实查证实法、令面包屑同形，原五院路径
  规则证伪）；废止条目 manifest 在档照录失效日（零区间仍 fail-closed）。
  实跑：`-relabel` 改标 4,451 行 TW法律→TW法規命令（幂等重跑 Updated=0）；
  重跑 `-ingest all` 新入库 2,253；库内 TW 终态 11,096（憲法 8 + 法律 1,028 +
  法規命令 6,682 + 條約協定 3,378，全 pending）。测试 `ingest/twlevel_test.go` +
  `twimport_test.go` manifest 分支（离线临时目录）。细则与订正见
  docs/sources-tw.md §5/§7.6。
- feat(us): US 法域 ECFR part 级解析入库——`parse/ecfr.go` 新增
  `ECFRPartSlices`（带字节偏移的 part 定位）、`ParseECFRPart`、
  `ExtractFRDates`、`ECFRTitleCheck`；`ingest/ecfrimport.go` 按 part 成法：
  同号组预扫描分桶 → HEAD 细编号细分 → `(CONTINUED)` 分段并入 →
  章级括注（law_id 缀 `_cN`、法名括注章 HEAD 原文）→ law_id 终检 →
  组合并导入，源码证据裁决、不可裁决 conflict fail-closed，台账恒等式
  Parts==ΣCounts；law=part、effect_level 一律「联邦规章」、生效日取注记
  FR 引用 ≤今日 最新日期（未来注记只入 notes）、注记照录原文、一律
  pending；CLI `openlaw-us -ingest-ecfr`（复用 -dry-run，同一 runner，默认
  离线）。实跑 8,258 法 / 230,271 条入库（台账 9,708 = ok 8,258 + merged 32
  + skip_reserved 1,344 + skip_no_date 53 + skip_empty 19 + skip_noname 2，
  conflict 0、failed 0；幂等复跑 imported 0）；测试
  `ingest/ecfrimport_test.go`（离线夹具）。细则见 docs/sources-us.md §5。
- feat(us): US 法域 ECFR 现行版全量留证——govinfo 通道从清单骨架升级为
  两级留证链路（`FetchTitleSitemap` title 清单 + `FetchPackage` 现行包，
  Range 断点续传 `.part` 保进度、写完改名正证；runner
  `ingest.RunUSBulkEvidence`；CLI `openlaw-us -collection ECFR -bulk`）；
  实数 49 个 title 现行 XML 全部落证 `incoming/us/ECFR/`（共 824,248,197
  字节，逐包 sha256 + import_log 留痕，零 part 残留；title-40 154MB 经
  5 轮续传完成）。集合名订正钉住：Statute Compilations = COMPS 收录，
  SCD = 最高法院裁判文书归 LocalCases 剔除；新增测试
  `TestUSGovinfoBulkEvidence`/`TestUSGovinfoPackageResume`/
  `TestUSGovinfoBulkColGuard`（httptest 离线）。US 库内仍 0 法：解析入库
  属写路径待拍板（细则见 docs/sources-us.md §1/§5）。
- feat(jp): JP 法域开通（schema v18，用户拍板 2026-11-30：废止侧都收、多版本
  都收、effect_level 按来源自行归类）——effect_level 新增 `JP憲法`/
  `JP法律`/`JP政令`/`JP勅令`/`JP府省令`/`JP規則` 六级（CSV 法令種別 × API
  law_type 两源互证，复合自署拆集相容，未知/Misc fail-closed）；新解析器
  `jp-0.1`（ingest/jp.go）+ CLI `openlaw-jp`（-ingest all|<law_id>、
  -fetch-missing 补采、-dry-run 只计数）。来源为 e-Gov 法令検索 bulk 包
  （laws.e-gov.go.jp，zip 285MB + all_law_list.csv）× API v2
  （/api/2/laws 枚举、/api/2/law_data 正文）；许可 PDL 1.0 + 出典记载。
- 实收：目录 9,579 法中 9,102 法/9,112 版/460,882 条入库 pending
  （jpn，FTS 与 article 表一致、integrity_check ok）；zip 无正文的废止/失効
  侧经 law_data 补采 574 件 0 失败；未施行版 1,391 个不入库（skip_future，
  与 CSV「未施行」○标记实测一一对应），整法未施行 14 法逐条列明；
  废止标记版（施行=废止同日，e-Gov amendment_type 8/3）463 法按 TW 同日
  废止判例 fail-closed 转人工不入库，正文留证 lawdata 层待补录，前版
  expire 按该日截止（已在库缺失时幂等补截止）；failed 0。
- 解析器与端点实查订正（坑账详见 docs/sources-jp.md §7）：句子正文在
  `<Sentence>` 子元素（首轮 3 法丢文已清零重入）；law_data 为路径参数且
  留证层带 `<law_data_response>` 包装层（首轮 570 fail 根因，拆包 fail-closed
  验 revision_id）；复合 law_type 21 例拆集相容；`MainProvision Extract="true"`
  非摘录信号（实测条文数不缩）。新增测试 `TestJPUnwrapLawData`、
  `TestJPLawTypeLevels`；十法夹具 `TestRunJPIngestOffline` 补废止标记版分区
  （I 链+标记版尾截、J 仅标记版不入库、幂等轮 expire 补截止）；
  细则见 docs/sources-jp.md、docs/design-multi-jurisdiction.md §2。

- feat(hk): HK 法域开通（schema v17，用户拍板 2026-11-30：zh-Hant 先行、仅现行
  清单、I 类照录清单自署「HK文件」）——effect_level 新增 `HK主法例`（O 主法例）/
  `HK附屬法例`（S 附属法例）/ `HK文件`（I）三级（照录来源三分法，不另行定性）；
  新解析器 `hklm1-0.1`（ingest/hk.go）+ CLI `openlaw-hk`。来源为 data.gov.hk
  CKAN × 香港电子立法 HKeL 联合 bulk 数据集（网页域 robots Disallow，不抓网页）。
- 实收：现行清单 3,173 章全部入库 pending（ok_inferred 3,173、失败 0：HK主法例
  840 / HK附屬法例 2,271 / HK文件 62；InEffect 2,360 / NoLongerInEffect 789 /
  NotYetInEffect 24 如实收录含已废止与未生效）；条文 92,205 条（含零条目章
  「全文」303 条、附表作用域编号「附表X第N條」11,508 条），FTS 重建后总数
  1,596,033 与 article 表一致、integrity-check OK。
- 解析器实查订正：首轮 644 章失败根因为附表内逐表重编号与正文相撞——修
  作用域标号「附表X第N條」+附表内未编号节并入当前条目；另修 num/@value 读取
  不 drain 子树导致父循环错位退出的潜伏 bug。正文 `name="s0"` 为电子稿结构
  marker 不参与标号（此前产生伪「第0條」25 条：空节不再出条目、带内容决议按
  皆缺原则落空号；印刷 num value="0" 的真第0條 7 章照录保留）；同号/空号相撞
  由兑底补注「X（N）」「（未编号 N）」并记入入库 Notes（空号 17、「未编号」21）。
- 运维雷坑入档：article_fts 的 article_id UNINDEXED，带触发器批量删 article
  为每小时级；正确姿势 DROP 触发器→批删→重建 fts→重建触发器→integrity-check
  （docs/sources-hk.md §7）。新增测试 `TestParseHKChapterXMLDupNos` /
  `TestParseHKChapterXMLS0Marker`；细则见 docs/sources-hk.md §5–§7、
  docs/design-multi-jurisdiction.md §2。

- feat(tw): 已终止條約協定纳入（用户拍板，订正 sources-tw §7.5 原「438 条全部
  fail-closed 转人工」口径）——入库层新增 Y pcode guard：层级未映射而 pcode 属
  Y 系列且页自署「簽訂日期」（條約页特征字段，非 Y 留证均无此字段）时按站内
  单元导航树归属映射 `TW條約協定`；「終止日期」照录民国换算写入
  `law_version.expire_date`，有字段而不可解析仍 fail-closed；时效左闭右开区间
  要求 expire 严格晚于生效日，实证 5 页同日终止/终止早于签订属页面自相矛盾，
  不臆造失效日也不置空 expire，skip_no_meta 转人工并逐条留指引。干跑先行后
  补录 433 条（ok 1 + ok_inferred 432）入 pending，幂等重跑 failed 0；库内
  `tw_y` 实查 3,378 条、TW 合计 8,843 条。新增测试
  `TestRunTWMojIngestTerminatedTreaty(Contradiction)`；详见 docs/sources-tw.md
  §5、§7.5。

- docs(sources): sources-tw §7.5 條約協定单元纳入实查收口——枚举对账：检索页
  188 分组自署合计 3,416 行，去重 pcode 3,383（33 行系站内重复挂行非遗漏）；
  留证 3,383 件齐全（新留证 2,684、复用 697、失败 2 件 rename 报错经核验
  文件完好，续跑 3,383/3,383 命中缓存、partial=false）；离线幂等入库：库内
  新增 2,945 条（均 pending、level=`TW條約協定`、生效日期非空 1927-02-19～
  2024-06-12，推断标注 75 条按溯源实数），skip_no_meta 438 条（已终止條約協定
  页无保守映射依据 + 3 条类别为地区路径串）fail-closed 转人工并逐条留指引；
  对账：站内 3,416 = 3,383 + 33 重复挂行，留证 3,383 = 入库 2,945 + 转人工 438，
  无「站内有而库内无」遗漏；tasks-opencourt-bridge 同步收口段。

- feat(tw): 條約協定单元纳入——schema v16 层级集新增 `TW條約協定`（加法式迁移，
  12 步重建保留既有数据与复核留痕，`TestMigrateV15ToV16` 真实旧库迁移验证）；
  tw-moj-v2 解析器新增條約協定形态：法規類別缺失且簽約國在场时按 fail-closed
  映射为 `TW條約協定`（不猜其他层级），簽約國/條約性質照录入来源元数据；
  正文走 `law-content law-agree` 容器内 `text-pre` 块原样整块抽取（不拆条，
  避免条約编号被误判为条文号），容器缺失 fail-closed 转人工；日期取生效日期
  （明示）→签订日期（推断标注）→两者皆无可解析日期 fail-closed；真实样本
  Y0000039（簽約國「聖文特（辛特）」「貝里斯」）与 Y0070428 验证。条目一律
  pending 待复核。详见 docs/sources-tw.md §5。

- docs(sources): sources-tw 條約協定单元实查收口——真实浏览器人工浏览翻页
  （单元页在 robots Disallow 区，不得程序化抓取）：入口为检索页
  LawSearchAgree.aspx，导航按国际组织/地区分 188 个分组（分组自署计数合计
  3,416），条目链接全部指向 `LawClass/LawAll.aspx?pcode=Y……`；打开样本 Y0000039
  详情页正常渲染（非 News 类 908 失效页）。与已留证 sitemap pcode 集交叉核对：
  11,818 个去重 pcode 首字母仅 A–U，**不含 Y 系列**——该单元与法规主体详情页
  机制同源但 pcode 集不相交，本轮回留证与入库不覆盖，属**范围外**非清单遗漏；
  其层级未进 §5 映射且页首自署声明条文文本不全，依「缺正文不猜」不推映射规则。
  §7.3-5 就此结案。

- docs(sources): sources-tw News 详情页抽样实查——sitemap 5,041 条 News 按 msgid 轴
  抽 18 条：14 条已失效（ErrorPage err=908，sitemap 收录已删除 News，样本失效率
  约 78%）、4 条存活；存活形态均为引用 pcode 法规的公布/修正公告（多为地方
  法规公告），未观察到独立法源形态，法规主体覆盖结论不变；被引用法规与
  pcode 清单名称对照留人工。條約協定单元页在 Disallow 区且浏览器通道当轮
  不可用，pcode 可得性待人工实查（§7.3-5；后经人工浏览实查结案，见前条）。

- docs(sources): sources-tw 规模完整性核对——16,859 与 11,818 差异根因查明：留证
  sitemap 总 loc 16,859 = pcode 法规详情页 11,818（去重无重复、路径全为
  LawAll.aspx、与 §7.2 站内系列分布实拉合计相同，法规主体清单**无遗漏**）+
  `/News/NewsDetail.aspx` 新闻详情页 5,041（非 pcode 范围）；§7.2「一律
  LawAll.aspx」与 §7.4「清单分批/时点快照」两处计数表述如实订正。范围缺口
  如实登记：News 详情页抽样与條約協定单元 pcode 可得性待人工（News 抽样结果见前条，
  條約協定见 §7.3-5，两项均已经人工实查结案，见前条）。兩岸協議按 §2 口径不收，地方自治法規/沿革见 §8、§7.3-3。

- feat(tw): TW 法域解析入库开通（-ingest，2026-11-28，用户拍板入库）——
  `ingest/twimport.go`（解析器版本 `tw-moj-v1`）只解析 `incoming/tw/` 已留证详情页
  入库，全程离线不抓取：title 含「系統訊息」的错误页拒绝；民國纪年→ISO（原样
  字串留 provenance）；生效日按修正日期＞公布日期推断并显式标注（机器不裁决）；
  层级映射 fail-closed——只认已实证的「憲法」单元与「中央法規 ＞ 五院 ＞」两形态
  （→TW憲法/TW法律，法域经 DeriveJurisdiction 推导），其余单元（含廢止法規）映射
  为空并 skip_no_meta 转人工；缺留证 skip_no_evidence 指引 -fetch；重复条目
  skip_dup_db 幂等；入库条目一律 pending 需人工落判。`cmd/openlaw-tw`
  `-ingest <pcode|URL|tw_xxx|all>`（+ `-dry-run` 只解析）与 `-manifest`，同库层
  runner 纪律。实测两阶段（仓外临时数据目录留证，不入仓）：试点 21 条留证全部处置——
  入库 17（1×TW憲法 + 16×TW法律，法域/pending/生效日库内实查核对）、4 條
  廢止法規单元 fail-closed 转人工，3 份无效 pcode 错误页样本在解析层拒绝；随后
  用户拍板全量——`-fetch` 经代理出口对清单 11,818 条一次跑全（新留证 11,813、
  复用 5、失败 0），`-ingest all` 离线终态计数 ok_inferred 5、skip_dup_db 5,460、
  skip_no_body 684、skip_no_date 2,087、skip_no_meta 3,582（exit=0），库内
  5,465 条（7×TW憲法 + 5,458×TW法律，一律 pending，库内实查核对）。全量新增
  暴露两形态并已落码：零条文零正文页（以编制表类表格页为主）归新状态
  skip_no_body fail-closed 转人工（`ErrTWNobody`，不算失败，表格解析留人工）；
  无条文结构的「令」类一页式文书按全文即一节入库（article_no='全文'，
  import_log reason 标注；`Importer` 提取层新增 MDContent 直取分支，防空 Articles
  误走 PDF 提取）。抽样发现：无效 pcode 返回 HTTP 200 + title「系統訊息」；廢止法規
  单元带明示「廃止日期」字段（废止标注形态就此实证）；pcode 首字母↔法類映射经
  全量再证不可靠（A 系列混入编制表）。**范围如实交代**：界面展示与更新包白名单
  （sources-tw.md §6）仍未开通。

- feat(ingest): TW 法域通道骨架（schema v15，2026-11-28）——`store/schema.sql` law CHECK
  追加 `TW憲法/TW法律/TW法規命令/TW行政規則/TW地方法規`（层级名取来源站原文，带前缀
  仅为防撞值技术标识；UI 按来源原文显示，AGENTS.md 跨法域话术口径）；`SchemaVersion=15`，
  加法式迁移 upgradeToV15（重建 DDL 含 v14 全部列为超集，迁移前自动备份；真实链路测试
  TestMigrateV14ToV15 验 v14 库 Open 升级不丢数据）；`DeriveJurisdiction` 五枚举→TW，
  nationalEffectLevels 护栏同步（本法域条目不进地域列，区划表零写入关系）；
  `ingest/twmoj.go` 照 xzfgm/us 先例：sitemap 清单发现 + 详情页留证
  （`incoming/tw_sitemap.xml`、`incoming/tw/<doc_id>.html`），主机锁死 law.moj.gov.tw、
  robots fail-closed、限速 ≥2s 硬钳、每次访问写 import_log、中断 partial 如实保留；
  pcode 校验 `^[A-Za-z]\d{7}$`，doc_id=`tw_<pcode小写>`；`cmd/openlaw-tw` 薄壳
  （-sitemap / -fetch[-manifest,-limit] / -ingest 未开通如实拒绝，同库层 runner 纪律）；
  本机直连不可达，通道可用性绑定用户代理出口。**范围如实交代**：解析入库、界面
  展示与更新包白名单（sources-tw.md §6）未开通；本批条目 pending、需人工落判。

- docs(sources): sources-tw 二次实查，TW 通道由阻塞转可开（2026-11-28，用户显式
  触发并提供全局代理出口）——`law.moj.gov.tw` 经代理隧道可达：站名自署
  「全國法規資料庫」（运营机关自署「政府機關—行政院—法務部」，法域显示名依此回填）；
  robots `Disallow: /` 但显式 Allow 详情页与 sitemap——sitemap 实拉 **16,859** 条稳定
  `pcode` URL，清单与详情页均可程序化（优于 govcn 两段式假设；检索页/沿革页仍在禁抓区，
  沿革走浏览器导出）；TLS 链经 TWCA 验证通过（吊销待补查）；层级原文称谓定稿
  （憲法/法律/法規命令/行政規則/地方法規，订正暂案「地方自治法規」；定义页原文照录）；
  版权采「政府資料開放授權條款—第1版」；站内自署单元随原文登记，司法解释/判例仍归
  LocalCases。不带代理本机直连仍超时，通道可用性绑定该代理出口（实现期写明）；
  废止标注形态未采到样本，如实留待补查。详见 docs/sources-tw.md §7。

- docs(sources): sources-tw 本地首查（2026-11-28，用户显式触发）——`law.moj.gov.tw` 与同段
  www 站 TCP 443 本地观察点不可达（IPv4 丢包超时、IPv6 拒连；对照探活排除本机成因），
  旧站域 `law.moeawis.gov.tw` 已不解析；按 bmfw 先例**本通道阻塞留证、不使用**，
  robots/URL 形态/TLS 链/页面层级/版权立场均因连接层被阻无法核实（未知≠否定）。
  浏览器通道（BrowserOS neo）同样不可达；重跑清单见 docs/sources-tw.md §7。

- docs(terminology): 跨法域话术口径拍板（2026-11-28，AGENTS.md 登记）——不预设立场，
  各法域各自表述、原文照录；UI 与文档禁用「域内/域外」类以某一法域为中心的相对
  表述（唯一豁免：各法域原文内部的相对表述随原文保留）；法域码为中性技术标识，
  显示名按来源站自署。sources-govcn 一处「境外 DNS 不可达」改「本地 DNS 解析
  不可达」（本机观察点事实）。新增 TW 法域开通设计检查点草稿 docs/sources-tw.md：
  未实查未实现，候选源/robots/TLS 全部待实查，联网待用户显式触发；层级名取来源
  原文，撞值冲突用技术标识+UI 展示原文解决；本通道条目不进地域列。

- feat(group): 沿革组归并与修订点记录（schema v14）（2026-11-28）——对标「征求意见稿→
  正式稿→修订版」归并的底座：law +group_code（沿革组归并键，空=未归并如实显示）、
  law_version +version_stage（草案|正式|修订，存量默认「正式」不编造）、新表
  law_revision_point（版本间条文级差异候选，default pending——机器不裁决）与
  revision_log（人工落判审计，署名+依据；修订点不是文档，不进 review_log 外键表）。
  加法式迁移（store.Open v13→v14 自动备份；只读消费方读 v13 按「未归并/阶段未标注/无
  修订点记录」如实处理）。SDK 新增 GroupMembers / LawVersionsWithStage /
  RevisionPointCandidates / ConfirmRevisionPoint（强制署名+依据+落判来源可区分）；
  桌面端法规详情新增「沿革组（同组版本）」面板与「看修订点」入口（pending 一律
  「待复核」徽章，不渲染权威摘要）；openlaw-group-merge CLI 默认试采（dry-run 报告），
  -apply 拒绝执行——归并确认必须走人工落判路径，CLI 不自动写库。真实链路验证：
  TestMigrateV13ToV14 用旧形态库重开验证旧数据到新 schema 不丢、默认值如实；
  sdk/desktop 测试全部离线临时目录语料。


- docs(reports): 缺法管线「旧版名在库」两条目现行版本核实收口（2026-11-27）——
  海关港澳公路办法与国际船舶保安规则均确认**库内即现行文本、无缺口**：前者引用名
  带「和驾驶员」系海关总署令第240号（2018）第十二项明文修改前的旧名（现行名在库
  govcn_bddea54eaec3）；后者引用名《国际船舶和港口设施保安规则》系正文所引 ISPS
  国际规则译名，非我国规章，且 2019 年第15号部令修正后名称未变（现行文本在库
  govcn_31f20f7712d7）。零补抓、零入库；定性台账/队列/verify 台账相应行更正；
  旧名别名已经用户批准登记（2026-11-27，-register -apply 署名 futuremeng，
  manual-review 12→13，登记前备份 openlaw-pre-20261127T154407Z-prealias.db；
  国际船舶保安规则引用名系 ISPS 译名，维持不登记）。
- feat(ingest): openlaw-ingest 暴露 `-whole-text` 全文即一节开关；11 个补抓目标逐名定性
  （2026-11-27）——缺法管线「还是由 agent 抓」批次：对 verify 台账判「转人工」的 11 个
  引用名逐名三通道复核（在库 name LIKE 无 LIMIT 全查 + 本地盘文件名变体 + xzfg 现行
  索引 join），逐名定性台账 missinglaw-11targets-qualify-20261127.csv。结果：**0 部需补抓
  入库**——已收录 6（含仅省略制定机关前缀 1、批准决议形式收录 1、变体名 1、
  旧版名收录待人工核版本 2、同名同版试抓重复回退 1）；已废止承接已收录 1（保守国家秘密法实施办法→实施条例
  第四十五条明文废止）；真缺 4 均为部门规章/地方政府规则，无自动通道（xzfg 库不覆盖），
  转 gzk/govlocal 人工清单。xzfg 索引命中的「义务植树实施办法」经浏览器同源留证试抓（LawID 53，全文即一节
  模式）后，逐名在库核对发现语料已收录同名同版（flk_6f758f15bee5，flk 批量下载存量），
  整行回退（import_log rolled_back，留证保留 incoming），教训固化为在库查询不得带
  LIMIT 截断。CLI 薄壳新增 -whole-text 绑定库层既有 WholeTextMode（同包透传测试）；
  manifest 以独立私钥重签，验证通过。
- feat(alias): 引用名人工登记入口 `openlaw-alias -register`（schema v13，新表 alias_log）
  （2026-11-27）——缺法管线收口「引用名≠语料名」映射的人工写入路径：worksheet CSV
  （引用名/法规编号/结论依据）逐行登记进 law_alias（source=manual-review，与语料内
  可溯源来源并列）。人工复核纪律在库层强制：-apply 必须 -reviewer 署名，逐条写
  alias_log（谁、何时、依据什么登记了什么；law_id 不带外键，审计不得被连带删除）；
  默认干跑只出「将会」计数。拒绝规则：编号不存在/与语料名称冲突或冗余/并列改判；
  语料同名多法允许并列登记（解析仍并列交人工不静默丢候选）；同一映射幂等跳过。
  撤销路径（action='remove'）未实现，登记史已在表可追溯。同步产出人工确认
  worksheet alias-register-candidates-20261127.csv（12 行：书名号变体 10、带年份
  宪法通称 1、电力设撞笔误 1）与四条人工清单 missinglaw-queue-{flk,govlocal,gzk,
  xzfg}-20261127.csv（共 13 行）。本批登记实弹数 0——人工确认尚未发生；真实数据
  目录已随 store.Open 升 v13（迁移前自动备份 openlaw-v12-20261127T045929Z.db）。
- feat(audit): 「法规形式」缺法候选 28 部逐名定性与 xzfg 现行索引全量核对
  （2026-11-27）——形态初筛的法规形式 33 部除已收录/已进其它桶 5 部后剩 28 部
  进补抓台账 missinglaw-formal-20261127.csv，通道路由：已收录 1、行政法规-xzfg核对 10、
  地方 9（其中 2 行为同一部法的书名号变体）、法律 7、部门规章 1。
  经用户浏览器在 xzfg.moj.gov.cn 同源页内浏览（限速 ≥2s/请求；政府公开资料，
  按用户明示指示忽略 robots 限制；程序侧仍不直连，证书吊销列表 fail-closed），
  发现现行索引端点 SearchFront，全量分页 61 页/1,189 条现行条目落
  xzfg-current-index-20261127.csv。新脚本 `scripts/missinglaw_formal_verify.py`
  （只读，复用 missingname_triage 同一规范化口径）逐名走四级定性 + 现行索引 join +
  母法现行形式事实注。结论：本批可补抓 0 部——近似候选 8 部均为引用名仅
  〈〉/《》书名号样式差异、语料已收录（转别名登记候选）；已废止承接 4 部
  （统计法/森林法实施细则→现行实施条例已收录，技术合同法→合同法/民法典已收录，
  国家建设征用土地/村镇建房用地条例→土地管理法及其实施条例已收录）；
  宪法按带年份变体名已收录；农村人民公社工作条例修正案为中央历史文件；
  电力设撞保护条例疑为电力设施保护条例笔误（已收录）；余 13 部现行索引未收录，
  按路由转人工（地方 govlocal 清单、法律 flk 人工核查、细则类疑部门规章转 gzk）。
  xzfgm 教训再验证：现行索引未收录≠缺法，必须母法/现行形式双向核对后才定性。
  本轮 Go 代码零改动、语料零写入；门禁全套复跑通过。

- feat(audit): 别名表实弹构建上线与引用审计复跑（2026-11-27）——在真实语料首跑
  `openlaw-alias`：扫描条文 14,768 条，抽出「以下简称」简称 1,898 处，落库 law_alias
  363 条（corpus-text 362、corpus-short_name 1，全部附出处条文号，零模型生成）；
  全称反查不到 442 处如实不收录并出巡检报告。refcheck 复跑（T=2026-11-26）：
  flag 2,908→2,885，unresolved 2,306→1,558（748 处引用经别名层解析消解），
  ambiguous 288→1,016（条例/办法/安排等泛用简称首次多候选并列，须人工消歧），
  缺陷候选 314→311；对基线 diff 新增 739/消失 762，其中新增缺陷候选 11 条
  （别名层把原悬空引用解出了目标，才能判缺号/改号）触发发布红灯，
    交人工落判，全部保持待复核状态（含别名指向错误→误报出口，系统不自动采信）。基线 findings-prev
  不动，findings-20261127.jsonl 已归档。900 名定性台账随别名层重跑刷新：已收录
  26→60 部（引用 108→856），待人工 576→556；xzfg 7 部非缺法结论不变。
  新线索：「以下简称」条款中 442 处全称反查不到（303 个唯一全称）首次进
  定性台账 name-triage-alias-fullname-20261127.csv；按形态词机分类初筛：证照凭证
  92、规划方案 40、目录清单 25、条约安排 15、司法解释类 12、法规形式 33、
  其他 86——法规形式 33 部（其中 1 部疑为语料原文 OCR 笔误「电力设撞保护条例」，
  应为电力设施保护条例，列待人工不臆改）是当前最可信缺法候选：均为语料
  条文内官方点名而库内无文本（如统计法实施细则、技术合同法）；证照/目录/
  规划类非法律文本不进补抓。近似候选 123 部出人工确认工作表
  alias-worksheet-20261127.csv（确认前不登记；openlaw-alias 目前只成语料内
  可溯源抽取，人工确认映射的登记入口属解析链写路径新增，按高风险变更
  另行处理）。
  本轮 Go 代码零改动，全部为既有工具的实弹运行与台账产出；门禁全套复跑通过。

- feat(scripts): 缺法名逐名定性脚本 `scripts/missingname_triage.py`（只读 sqlite、
  不联网、不写库）——对缺法清单 900 个引用名/2,306 处引用逐名定性，产出
  定性台账 data/reports/name-triage-20261127.csv。四级判据与库层
  `validate.ResolveLawName` 同口径：①全语料名解析链精确命中（full_name/short_name/
  alias/国名省略变体，链上只放语料原始名，宽松归一只作用查询侧）；②宽松归一
  近似候选（NFKC、去括号标点与国名前缀，仅并列供人工确认，不自动判）；
  ③「实施〈X〉办法」类母法抽取；④司法部现行索引（xzfg）对照与「现行文本: X」
  说明再解析。分桶结果（名/引用）：待人工定性 576/852、近似候选-需人工确认
  123/188、非缺法-非法律文本 98/204、已废止或被取代-xzfg对照留证 46/248、
  已收录-非缺法 26/108、实施性文件-母法已收录 15/17、非缺法-解析残留 9/638、
  承接替代-现行文本已收录-非缺法 7/51。关键反转：xzfg 台账「未收录」7 个原
  补抓候选经现行文本再解析全部指向在库法规（如革命烈士褒扬条例→烈士褒扬
  条例），确认非缺法——真缺法候选当前为 0，缺法叙事收口为「覆盖与别名问题，
  非镜像缺法」。台账输入 missing-laws CSV 的 19 行 HYPERLINK 公式污染在脚本内
  就地修复。近似候选桶是 law_alias 批量登记的直接输入；待人工桶按台账通道
  分批走官方渠道核查，脚本一律保守不猜（只读、可复跑、逐行留证据链）。

- feat(ingest): govcn 通道新增司法部国家行政法规库 Kind `xzfgm`（xzfg.moj.gov.cn，
  gov.cn 体系官方注册源）：主机锁死 XzfgHost、详情页形态
  `/front/law/detail?LawID=<数字>`、doc_id `xzfg_<LawID>`、留证 incoming/xzfg/、
  专属解析器（text-title 取名、text-bottom 取正文并剪除历史沿革块）；
  CLI `-source xzfgm` 与桌面端同路径（docs/sources-govcn.md）。同日实查：站点证书
  被 CFCA 当日 CRL（含 1226 条吊销项）列为已吊销，程序侧 TLS 直连按 fail-closed
  纪律拒绝抓取并如实报告，未开任何 TLS 例外（无 InsecureSkipVerify/自定义校验）。政府公开资料不因证书批量吊销事件放弃补抓：同日实弹改走浏览器站内抓取留证通道——真实浏览器（BrowserOS neo，与站点同源）页内 fetch 详情页 HTML 存留 incoming/xzfg/（逐条间隔 ≥2s，限速纪律不变），导入复用既有留证（fromCache，不联网不核验 TLS），import_log 与溯源 notes 写明吊销事实与获取途径。但补抓结论反转：14 部现行版逐法核实全部已同名收录于语料（flk 通道含版本链与条文），非缺法；重复登记同日机械回退（备份与留证保留作复核交叉比对），“未收录于现行有效索引”不构成缺法判定，缺法必须基于全语料名匹配后再补抓；xzfgm 通道与留证路径对真缺法可直接复用（docs/tasks-opencourt-bridge.md）。

- feat(validate): 僵尸引用审计 P1（docs/design-stale-ref-audit.md）——新增库层
  runner `validate.RunRefCheck` 与薄壳 CLI `cmd/openlaw-refcheck`：在判定日 T 扫描现行
  有效条文中的《X》第N条式跨法引用，按目标法规/条文在 T 的时效分桶（已废止/已改号/
  缺号/歧义/未入库/状态未知/尚未生效），产出 findings.jsonl 证书与可选 HTML 报告；
  证书带条目编号与 SHA-256 可回官方留证文件反查，--diff 报相对上一版的增量。
  默认只读试采不写库（与数据自检同路径的 validate_log 除外，只读连接下如实声明未写入）；
  T 绝不取本机时间（-T > 语料标注 > 语料内最晚版本生效日，依据随报告输出）；
  unresolved/ambiguous/断链一律不进缺陷计数，缺陷候选全部 pending 交人工落判（P2）。
  门禁：gofmt/build/vet/`go test ./... -count=1` 全绿；validate 包新增判据锁测试
  TestRefCheck*；空库冒烟：无 -T 拒答、非法 -T 拒答、零库如实报零。
- feat(desktop): 僵尸引用审计 P2——schema v12 新增审计表 ref_flag + 审计流水
  ref_flag_log（加法式新表、免迁移）；新增 `validate.RefApply/RefJudge/RefReviewBulk`
  等库层入口：重跑不推翻人工落判、撤销只删机器写入行且审计保留、落判强制
  署名+依据、批量先干跑且范围变化即中止。CLI 增 -apply/-undo（仅此开可写连接）；
  桌面维护区新增「引用审计」面板：扫描只读产候选，逐条/批量人工落判，侧栏
  待分诊计数，reader 版不给入口。门禁：条目模板按钮 7→8 处，绑定契约
  测试覆盖 6 个新入口；桌面与 validate 包均带同包测试。
- feat(validate): 僵尸引用审计 P3——发布闸口接入 pack 发版流水线
  （docs/design-stale-ref-audit.md §7/§10）：库层 `validate.RefGate` 只数 `-diff`
  新增里的缺陷候选；CLI 退出码固定 0=通过 / 2=错误 / 3=红灯（新增缺陷候选
  禁止发布，unresolved/ambiguous 与断链降级的新增如实列出但不阻断），基准
  缺失按首次审计全量判定并如实声明；HTML 报告新增问题明细节，每条可点回
  引用方/现行版本/末含所引条文版本/归因决定留证文件（按 document.file_path
  以报告为基准解相对链接，不可解析时如实显示条目编号）。release-process.md §3
  插入「引用审计闸口」步，Makefile 增 `refcheck-gate`。新增 validate/cmd 同包
  离线端到端测试；前端未动。
- fix(validate): manifest 私钥容忍 pack keygen 的落盘换行——真实语料实测：发版用
  `openlaw-pack keygen` 生成、deploy.md 约定共用的 ol-2026a 钥匙被 validate
  BuildManifest 直接拒为「私钥文件格式错误」；pack 侧加载点早已 TrimSpace，
  validate 是唯一例外。loadPrivateKey 现先 TrimSpace 再 hex 解码，非法密钥仍拒。
  新增 manifest_key_test.go：带换行密钥的 BuildManifest 验签通过、垃圾密钥拒绝。
- feat(validate): manifest 纳入 html 留证层——BuildManifest 扫描面由 pdf/docx/txt
  扩为含 html/。html 保存件是部分语料的唯一留证文件，此前真实语料 206 条缺陷
  候选因引用方 html 断链被整批降级为「证据不足」；纳入后 CheckDocument 对其给出
  真实链路判定，篡改防护与 pdf/docx 同权（OL-1007）。真实语料复跑：降级
  206→0，缺陷候选 108→314。测试：html 层纳入前后断链如实、篡改命中哈希断言。

## v0.2.2（2026-11-23）

- fix(desktop): panic 不再静默——窗口主链路的 panic 先把报告（UTC 时间、程序
  版本、panic 值、堆栈）追加进数据目录的 crash.log，数据目录写不进时落在系统
  临时目录的 openlaw-crash.log；写完原样 re-panic，退出码与 stderr 行为不变。
  后台 goroutine 的 panic 不经此路径，照旧只上 stderr，已如实写明。
- ci(release): 发布说明补 Windows SmartScreen（未签名 exe：更多信息→仍要运行）
  与 crash.log 位置段，与既有 macOS 右键段共同构成首启指引。

## v0.1.0（2026-11-03）

首发。发布说明（16.3 要求四数）：新增法规 28,952 部 / 文档 36,109 件；
失效法规 0（首发不含失效关系）；**待人工确认 36,109（全部 pending——语料
尚未经人工复核，界面与 CLI 一律如实显示待复核）**；已知冲突 0。
首发基础包 `base-cn-20261102`（zip 约 1.1GB，108,328 个文件，签名密钥 ol-2026a，
公钥已内置受信名单；端到端信任安装已演练通过：空库导入 → 全部 pending →
pack_log applied → FTS 与源库一致）。EU 基础包待 GDPR 全文试点（RL-1，配额窗口）；
US 基础包待官方批量包全文导入——空桶如实不产包。
已知边界：pack 安装后的数据目录不含 manifest 巡检层（完整性巡检用
`openlaw-pack verify` 对包执行；数据目录 manifest 由语料生产者经
`openlaw-check -build-manifest` 生成，属后续版本项）。

## v0.2.1（2026-11-23）

发布四数：新增代码改动 2 项（修复 1 + 发版自动化 1）；无数据模型变更，
schema 不变（免迁移）；待人工复核口径不变；回滚方式：revert 本发布提交即回到 v0.2.0 行为。

- **修复：二进制无版本注入**（v0.2.0 发布时桌面端二进制不知道自己的版本）。
  `desktop/main.go` 新增 `var version` 单一来源（同 OpenCourt 纪律）；发布流水线在
  tag 事件下经 `-ldflags -X main.version` 注入 Linux/Windows 直构与 macOS
  build-app.sh（`VERSION` 环境变量，与既有 Info.plist 注入并存）；release 作业新增
  tag↔`desktop/main.go` 互检，不一致拒发。界面「库总览·技术信息」与「设置」
  折叠新增「程序版本 vX.Y.Z」行（本地构建如实报树上声明的最近发布号）。

- **发版自动化**：新增 `.github/workflows/release.yml`（tag 触发）——三平台
  production 桌面构建 + 五平台 CLI 交叉编译 + GitHub Release 发布（含
  SHA256SUMS；tag↔CHANGELOG 互检门禁；同 tag 重跑幂等）；ci.yml 新增
  production 构建门禁（AGENTS.md 既有门禁首次进 CI）。macOS 经
  build-app.sh 出 .app（TCC bundle 身份），Info.plist 版本在签名前由 tag
  注入；语料包仍按 docs/release-process.md 流水线另行发布。

## v0.2.0（2026-11-21）

- **修复：JS 渲染文案穿透设计门禁（「语料」5 处 + 主视图 ISO UTC 时间戳 2 处）**。
  数据层内部词「语料」曾出现在条文检索页头、时效分面脚注与徽章、部门法词表缺失说明
  与检索面板头 `title`，一律改为「法规库数据」（AGENTS.md：语料→法规库）；官方目录
  与完整性档案的「生成时间」原样渲染 RFC3339 UTC，现经 `fmtWhen` 显示本机时间、
  UTC 原串留 `title`。同轮：完整性档案折叠外不再出现「数据格式版本」、许可缺失显示
  「未记录」而非「—」、数据自检明细的留证文件路径收进 `title`、两处按钮冗余动作
  `title` 删除。门禁：新增 `TestVisibleTextNoInternalJargon`（剥注释扫可见文案 +
  `generated_at` 必经 `fmtWhen`），冒烟新增「目录时间为本机时间」。

- **修复：计数占位符与停不下来的进行态**（诚实展示纪律）。筛选栏摘要原写作「— 部法规
  符合当前条件」——那个破折号是未知计数的占位符：请求在途时读起来像一个数，失败后永远
  留在屏上，而同一屏下方列表正写着「读取失败」；面板头也会永远停在「正在取列…」。进行态
  是承诺不是装饰：现摘要句分「正在统计…」/「N 部法规符合当前条件」两句交接，失败改口为
  「计数未能读取，失败原因见下方列表」，面板头改口为「取列未完成，原因见下方列表」。
  同轮把字体栈提为 `--font-ui`（品牌字「法」原用 `sans-serif`，实际落在 UA 默认字体上）、
  向上投影提为 `--shadow-up` 并给深色取值、`html` 与 `body` 都加 `overflow-x: clip`。
  设计体检 FAIL **11 → 9**（FAIL 48 / FAIL 34 归零），余下九处全部是 `docs/design-ui-language.md`
  明文采纳的立场，无一是未修缺陷。门禁：新增 `TestCountStatesAreWordsNotPlaceholders`，
  冒烟新增「取列失败时进行态改口」（真的把取列绑定换成拒绝再换回来）与
  「计数到手才交出句子」。

- **打磨：按下态、图标与浏览器表面**。① 全站此前 13 处 `:hover`、0 处 `:active`——按下
  瞬间界面毫无变化；现统一给出 1px 位移加底色/亮度变化（不用缩放：数据密集界面里缩放
  会让整屏发抖），禁用态不装作按得动。② 折叠三角 `▸`、关闭按钮 `✕`、面包屑与「查看全部」
  的 `›` 原为 Unicode 字形——随平台换字体就变样、尺寸对不上 16px 线性图标、深色下不随
  前景翻转；现全部走 `ICON_PATHS`（新增 `close` / `chevron-right`），静态折叠组头挂
  `data-icon`、动态产出的两处内联 `icon()`。字号按钮 `A−` / `A+` 保留文字形态（那是字号
  本身的隐喻）。③ 选区、插入符、滚动条原为 UA 默认值，深色面板上刺眼；现 `::selection`
  用 `--acc-soft`/`--ink`（并入 `TestTokenContrastAA`，第 12 组实算）、`caret-color:
  var(--acc)`、滚动条滑块用 `--muted` 并悬停转强调色。门禁：新增
  `TestIconsAreSVGNotGlyphs`（含折叠组头逐行核对图标声明）与冒烟「法域卡箭头是注入的 SVG」。

- **修复：补救指引与图标按钮不再只活在 `title` 里**（WCAG 1.4.13 / 4.1.2）。审计扫出
  HTML 11 处 + JS 10 处说明只挂在 `title`，而 `title` 对键盘与触屏用户完全不可达。
  其中两处会直接改变用户对结果的判断：① 取列封顶「本次列出前 300 部，其余请用条件
  收窄」；② 条目行「未标注」缺哪些字段、去哪补。现两处均写进可见文字（`.pc .capnote`
  与 `.miss` 正文），并按诚实展示纪律收紧——没有补录入口的字段（发布机关）只如实列出、
  不指路。六个图标按钮补 `aria-label`（`title` 不是可靠的可编程名称），开合状态仍由
  `aria-pressed` 报。余下 `title` 逐处复核为纯核对细节（UTC 原始时间、任务参数、
  精确计数明细），保持原样。**这是规范级修订**：`docs/design-ui-language.md` 原两处
  明文要求「挂在 `title` 里」的条文已改写，并新增「`title` 的用途边界」条。
  门禁：`TestGuidanceNotTitleOnly` 与冒烟「缺失说明不藏在 title」「未封顶时不谎报上限」。

- **修复：文字对比度（WCAG AA）**。审计复算发现多处前景/底色低于 4.5:1，其中
  工具只报了深色那组，浅色与软底徽章是人工复算才发现的：
  ① 深色主题强调色底上的白字——`--acc #6ba4ff` 上 **2.51:1**、`--ok #4fb37c` 上
  **2.60:1**；② 浅色 `--muted #67788c` 在三种表面上 **4.52 / 4.22 / 4.10**，
  而它被用在至少 8 处 11–12.5px 小字；③ 浅色软底徽章 `--ok/--ok-soft` **4.43**、
  `--warn/--warn-soft` **4.30**；④ `.item .miss`（承载「未标注」补救入口）被
  `color-mix(... 78%, transparent)` 再调淡到 **2.89–3.02**。
  修法：新增一对随主题翻转的前景令牌 `--on-acc` / `--on-ok`（深色取 `#171e26`，
  可到 **6.70 / 6.46**）并用于 `.brand .mark`、`button.primary/.ok`、`.fchip.on`
  （原先 `.fchip.on` 用 `var(--panel)`、其余写死 `#fff`，同一件事两种做法是根因）；
  浅色 `--muted → #5b6b80`、`--ok → #187a48`、`--warn → #9d5c0a`；`.item .miss`
  改用满不透明 `var(--muted)`，与 `.vlist li.miss` 同一处理。深色主题除前景令牌外
  未改动，强调色一律未降饱和——降饱和是把可达性问题藏进观感，不是解决它。
  新门禁 `TestTokenContrastAA` 从 `:root` 与深色块读出令牌实际色值，按 WCAG 相对
  亮度公式**实算** 11 组前景/底色 ≥ 4.5:1，并禁止前景写死 `#fff`/`white` 与用
  `color-mix` 再调淡次要文字；反向验证时它复现出审计的原始数字（4.22 / 4.10 /
  2.51 / 2.60）。design-lint FAIL 由 25 降至 11（WARN 40 深色对比度归零、
  FAIL 7a 颜色字面量归零、FAIL 48 由 12 处降至 1 处），基线已收紧。
- **清理：令牌兜底是死代码且色相不一致**。`.guide` 与 `.vresult.*` 写成
  `var(--warn, #b8860b)`、`var(--ok, #2e7d32)` 等形式——令牌恒定义，兜底永不生效，
  而兜底色相与真实令牌不同，`--warn` 调整后更是直接误导读者。已全部去掉。

- **修复：列表条目键盘不可达（P0，无障碍 A 级）**。七个列表（按条件筛选、首页
  关键词命中、法规详情条款、条文检索、例外队列、地域标引、部门法标引）的条目行
  原为 `<div onclick>`：鼠标可用，键盘与开关控件用户**无法打开任何一条法规原文**
  （WCAG 2.1 SC 2.1.1 键盘操作、4.1.2 名称/角色/值，均为 A 级）。现一律改为原生
  `<button type="button" class="item|lawcard">`（行内 `<div>` 随之改 `<span>`，
  类名与视觉不变），并补上焦点去向：键盘激活条目后焦点进入右列详情
  （`#detail` 加 `tabindex="-1"`，`preventScroll` 不弹页），Esc 或 ✕ 关闭后焦点
  回到打开它的那一行。样式层新增 `button.item, button.lawcard` 复位规则，
  背景仍由 `.item` / `.lawcard` 各自决定。
  门禁两条防回退：`TestListRowsKeyboardOperable`（结构：条目类名只允许出现在
  原生交互元素上、七处按钮齐备、`#detail` 可聚焦、关闭须还焦点）与接线冒烟
  「条目行是按钮（键盘可达）」（运行时产出）。已做反向验证：任一处改回 `<div>`
  即两处断言同时变红。审计中确认 `.fchip` / `.card.big` 本就是 `<button>`，
  本次按仓库既有正确做法统一。

- **前端设计体检接入（建议性 → 棘轮门禁）**：检查器为 vendored sloplint 静态层
  （Nutlope/hallmark@407fa68，MIT，仅 Node 内置模块、不联网不开浏览器），
  装在**用户级全局技能** `~/.claude/skills/design-lint/`（跨项目通用，
  自动发现体检目标 + 基线棘轮包装器）；本仓库只留自己的基线
  `.design-lint/baseline.json` 与 `make design-lint` 入口。口径是「FAIL 只准减少」
  而非跑绿：sloplint 的 FAIL 层不可豁免、豁免上限 3 条且必须写成 Hallmark CSS stamp，
  本仓库不引入 stamp。当前基线 FAIL 25 · REFLEX 113 · WARN 11；已核实并如实记录的缺陷：
  **深色主题对比度不足**（`--acc #6ba4ff` / `--ok #4fb37c` 上叠 `#fff` 为
  2.51:1 / 2.60:1，低于 4.5:1；浅色 5.12 / 5.02 合格）、12 处颜色字面量绕过令牌、
  111 处间距不在 4px 阶梯、字体栈只在 body 一处且未令牌化
  （更正：先前记为「无字体栈」有误，`.brand .mark` 用 sans-serif 绕过了它）。与本项目规范冲突的三条（Hallmark stamp、
  大写字距标签、中点串联元信息）立场已定：保持现状，见 docs/design-ui-language.md
  「设计体检」与 AGENTS.md「设计技能与外部工具」。渲染层（`--render`）刻意不引入——
  本前端 DOM 经 Go 绑定填充，`file://` 直开是空壳，必误判。
- **分类模型 v11（docs/design-taxonomy.md 已批准 + store 层已实施）**：多维正交标引——law
  +部门法标引 5 列（与 region_* 同构）+ doc_form；新表 dict_subject（CN7+EU12+US12 词表种子，
  按法域全覆盖）/dict_doc_form/subject_log（批次可撤销审计）；时效状态不落列，经
  `law_status` 视图派生五态（「已修改」按版本链判定，relation 不参与时效）。加法式迁移
  v10→v11（纯 ALTER，迁移链前预清理视图）；只读消费 v10 语料按「未标注/未知」如实处理。
  补标工具 `openlaw-subject` 已实施：默认 dry-run 出全量分类 CSV，`-apply` 部门法只写
  名称规则命中（机器建议 · 待复核，署名留空）、文档形态全自动补判，逐笔 subject_log
  审计，`-undo <batch_id>` 整批撤销且不回滚人工落判；**智能体自审扩展**已实施——
  `agent_review.classify` JSON 增 `subject_code`/`subject_confidence`/`doc_form`，
  达门槛（与自动确认同一 0.85）写 auto 建议（署名留空 = 待复核，永不代签人工），
  与 confirm/escalate 裁决无关；词表外码 fail-closed 不写入并如实留痕；
  审计署名 `agent:<model>` 可经 `-undo agent-<model>` 整批撤销。**桌面「部门法标引」面板已实施**
  （维护工作区，复刻地域面板交互）：确认/改选/驳回/清除一律署名+结论依据、逐笔 `subject_log`；
  批量先干跑计数再执行（数不符即中止，可按法域缩小范围）；文档形态只读展示（全自动、无人工
  队列）；词表外码库层 fail-closed 拒判，见 `desktop/subjectreview.go`、`ingest/subjectreview.go`。
  **浏览侧 v11 消费已实施**（docs/design-taxonomy.md §6）：筛选栏分面顺序固定为
  法域→效力等级→部门法→地区→公布年代→时效状态→复核状态→来源（顺序由 ui_contract 门禁）；
  部门法分面以词表标注、「未标注」如实成桶；时效分面唯一出口 `law_status` 视图，
  只读消费 v10 语料（无视图）时分面与徽章如实缺席并说明原因，不渲染假「未知」；
  条目页信息卡按 §6 字段序给出时效徽章（五态映射集中一处 `TIMELINESS_BADGE`）、
  部门法（含机器建议/已复核标记）与文档形态，见 `LawMeta`。分类列表页头部折叠统计
  未实施（当前浏览形态为分面平列，逐类折叠统计留待后续）。

- **产品评审落地（引用核验 / 复核兑现 / 发行版分档 / 度量）**：
  - **粘贴即核验**（P0-2）：桌面端新增主工作区面板「核验引用」——把判决书、合同或
    备忘录里的一段引用原样贴进来，库层 `validate.VerifyCitationText` 认出法规名称
    （全称/书名号/库内简称/别名表）、条款号（阿拉伯与中文写法按数字在同一生效版本内
    对应）与引用时点，判定仍走与 CLI 完全相同的 `CheckCitation` 六环节链路；界面按
    六态（引用正确／文字不一致／未找到／同名需人工／已失效／断链不给结论）逐态给出
    下一步，绝不把任何一种压成「未找到」。中文条号解析在 `parse` 侧补齐（含
    「二千零二十六」一类写法）。时点口径如实声明：文中没有日期时按本机今天判定并说明；
    用户在界面显式指定的时点优先，且声明里给出**实际使用**的日期。
  - **复核兑现进度**（P0-1）：`ingest.ReviewCoverage` + 常用法规参考清单
    （`ingest.PriorityLaws`，99 部，按实务领域分组）在「库总览」给出两个可核对的数字
    ——清单内已收录/已复核多少、全库已复核比例——并点名缺失与未复核条目（截断时如实
    说明还有多少未列）。清单性质必须在界面与报告中原样声明：**本项目按实务高频领域
    整理，不是官方认定**。命中口径与法名解析一致（全称 → 简称列 → 别名表），别名表
    不存在时按「无别名」如实处理。
  - **精简核心包**（P0-3）：`openlaw-pack build -core` 只导出清单内法规（首装不再
    必须搬 1.1GB 全量库）；`pack.BuildOptions.Names` 与地域/法域过滤取交集，名单
    一条不中一律如实失败，不产出「看起来成功」的空包。
  - **发行版分档**（P1-1）：桌面端新增 `-edition reader|full`。`reader`（只读查询版）
    收掉人工复核、地域标引与逐条采集的入口，保留检索/筛选/核验与取数（装官方包、导入
    更新包）；档位由后端给出、前端据此裁剪导航，档位说明与无法识别的启动参数一并如实
    展示。隐藏的是入口，不是能力——CLI 与消费方 SDK 不受影响。
  - **检索的诚实出路**（P1-4）：`search.SearchGuided` 在零命中时给出「为什么」
    （本库按原文逐字检索、不做同义改写；长句切词特性）与「可以怎么做」
    （换更短的词；该词若确为库内简称则给出所指法规全称；到「按条件筛选」确认范围或
    获取最新法规）。命中数达上限必须说明「库里可能还有更多」。检索本身仍不重排序。
  - **本机度量**（评审「建议补的度量」）：schema **v10** 加法式新增 `usage_event`
    台账（只记事件种类与结论，**不记检索词、法名、引用内容与案件内容**，无任何上传
    路径）；`metrics.ReportFor` 聚合最近 30 天的首启漏斗、零命中检索率、引用核验次数、
    人工复核吞吐、例外队列积压与溯源校验失败率，在「库总览」折叠内展示。旧语料无台账
    表时如实报「本机尚未记录」，绝不把未记录渲染成 0。
  - **迁移留痕可见**（P1-6）：自 v10 起每次真实结构迁移都在 `meta.migration_report`
    留下「从哪个版本来、备份在哪」，「库总览」据此如实说明本机数据被升级过；
    schema 版本比较改按数值（双位数起字符串序会失真）。
  - **期望管理**（P1-5 / P2-7 / P2-8）：欧盟/美国通道在库总览标注「实验通道」，
    空桶仍如实显示 0 但收在折叠内；库总览新增「数据来源与可信度」卡（数据来自哪里、
    本工具只做核对与留证、不替人裁决、不构成法律意见）；智能审核面板常驻一行说明
    机器确认**不等于官方认定**；新增面向用户的 `docs/user-guide.md`（能做什么、
    不能做什么、数据从哪来、出问题怎么办）。
  - 已知边界：① 度量只在 v10 及以后有记录，v9 及更早语料的历史无从回溯；② 常用法规
    参考清单由本项目整理，名称写错会让「尚未收录」失真，改动须逐条核对官方名称；
    ③ 粘贴核验认不出法规名时只报「认不出」并给补法，不做任何猜测；④ `-edition
    reader` 只裁剪桌面界面入口，不构成安全边界（同一二进制仍可用 CLI 写入）。

- **修复：`make dev-desktop` 报「缺少 wails CLI」（其实已装）**：`go install` 的产物落在
  `$(go env GOPATH)/bin`，该目录常常不在 `PATH` 里，旧目标只查 `PATH` 便直接退出——
  装了 CLI 也起不了开发模式。现改为 `PATH` 与 `$(go env GOPATH)/bin` 两处都找，
  真正缺失时才报错并在提示里给出该目录位置。桌面端调试链路（`wails dev` 热更新、
  VS Code/dlv 带 `-tags desktop,production,devtools` 断点）本机实测可起窗口与 dev server。

- **契约补齐 · OpenCourt 对接 OL-3/OL-4（P1）**：① 新增 `sdk.ListElements(caseType)`——
  按案由返回**已复核确认**的构成要件（`element_id`/`name`），供上层作为封闭候选集
  （模型只能从中选一或留空）；待复核要件一律不进候选。案由未登记 → `not_found`；
  已登记但无已确认要件 → `ok` + 空表 + 「尚未复核确认」提示；旧语料未记录确认状态时
  全部按待复核处理并如实说明。② 法名规范化与别名解析开通（数据模型 **v9**，加法式新增
  `law_alias` 表，迁移前自动备份）：`ResolveVersion`/`CheckCitation` 现按
  全称 → 简称列 → 别名表 → 国名省略式名称规则（`name-prefix(R1)`）四级解析，命中依据在
  `Data.resolved_from` 与 `warnings` 如实标注（含别名出处条文号）；别名**只**来自语料内
  可溯源信息（`law.short_name` 登记、官方文本「以下简称」条款），**不由模型生成**；
  同名多法/别名指向多法且时间点无法唯一确定 → `need_manual` + 新错误码 **OL-1010** +
  `Data.candidates[]`（并列交人工，绝不自动采信）。构建与巡检：`openlaw-alias`
  （默认试采不写入、`-apply` 落库、`-csv` 巡检报告、`-stats`/`-lookup` 只读）。
  真实 v8 语料只读探针：含「以下简称」条文 14,768 条、可抽取候选 1,453 条；
  正式构建需先把数据目录迁到 v9（触发迁移前自动备份），留待人工在真实语料上巡检执行。
  详见 docs/tasks-opencourt-bridge.md、docs/api.md、docs/data-dictionary.md。

- **欧盟限流任务卡 · RL-3/RL-5/RL-4（阶段三）**：① Cellar 抓取内建 429 指数退避
  （60s→120s→240s 封顶 3 次、单次等待封顶 10 分钟；出现 Retry-After 即遵从；
  退避等待点响应取消；探测不退避——立刻如实报告窗口状态）。② 限流可观测：
  `openlaw-stats eu` 只读聚合既有留痕（按日 429 率/成功率/字节 + 法规编号归因，
  报表不新增任何请求）。③ 批量抓取骨架：`openlaw-eu-text -batch <队列.json>`
  断点续传（每部即时原子回写；done 不再发请求、failed 保留待人工）、连续限流
  熔断（默认连续 5 部即整批中止，剩余如实留待采）、CSV 批次报告。
  实网小样本测速与分批窗口属 M2 执行期事项，未假装完成。
  详见 docs/tasks-eu-rate-limit.md。
- **多法域 · 阶段二（美国全文入库 + 欧盟桌面接线 + 法域切分基础包）**：
  ① 美国联邦法规全文入库开通：`openlaw-us -ingest` 解析官方批量包解出的
  USLM XML 入库（条文边界来自 XML 结构零猜测；法域自动标注为美国；
  **新条目一律待复核**；原始 XML 归档留证并记哈希；生效日期必须由批量包
  元数据提供，绝不猜测）。批量包本体下载仍由用户经官方渠道自行完成。
  ② 「获取最新法规」新增**获取欧盟官方全文**：按法规编号获取欧盟法规正文
  （默认先试取；与命令行同一执行路径；限速护栏程序固定；中断如实保留）。
  ③ 数据包按法域切分：`openlaw-pack build -jurisdictions EU|US|CN|none`
  产出对应法域基础包（清单外取值拒绝；空桶如实失败不产空包；法域身份随
  签名保护）。详见 docs/design-multi-jurisdiction.md、docs/sources-us.md。

- **契约补齐 · OpenCourt 对接 OL-1/OL-2（P0）**：① sdk 三出口（关键词检索命中、
  条文详情、版本解析）新增显式**效力状态** `effect_status`
  （现行有效/已被接续/已废止/待人工落判/未知）——判定收回语料层，只依据版本链与
  **已复核确认**的废止/接续关系；关系未经人工确认时绝不显示「已废止」，判不出如实
  「未知」。上层应用不再自行推导效力。② 新增**构成要件导入**（`openlaw-element`）：
  CSV/JSON 导入（默认试跑不写入，`-apply` 才写入；关联不到条文的行如实拒绝并报告）、
  重复导入更新而不重复新增、人工已确认的结论不被重导入顶掉；人工落判必须署名 +
  结论依据并全程留复核记录；数据模型 **v8**（要件新增确认状态列，存量一律「待复核」，
  迁移前自动备份）。要件比对（AnalyzeElements）对未确认要件给出「待复核」提示；
  民间借贷案由样板端到端打通。详见 docs/tasks-opencourt-bridge.md、docs/api.md。

- **响应式分档修复（窄窗口溢出带与挤没）**：① 详情列改按「每列最小可用宽」分档——
  440（≥1440）→ 380（1151–1439）→ ≤1150 起浮层（旧实现 ≤860 才浮层，861–1150 段
  主列被挤到约 270px）；浮层补 Esc 出口（不得只有 ✕）。② 「获取最新法规」双列表单
  ≤1240 单列（旧断点 ≤1080 在 1081–1235 段与详情列并存时横向溢出）。③ ≤860：侧栏
  收窄、筛选栏紧凑化（仍在左列不挪位）、构成条标签列收窄、首页搜索框堆叠、精确数字
  表横向滚动而不是挤换行；≤720：表单 label 纵排、工具条输入自适应、顶栏芯片收紧。
  ④ 清除 browse-split 死规则（筛选栏迁入左列后无消费者）。新增门禁
  `TestResponsiveTiers`（分档在位、浮层键盘出口、死规则不回流）；
  design-ui-language.md「三栏布局/分面组」两节的窄窗口描述同步为分档口径。

- **交互评审修复（第二批：命名、封顶出口与流程锁定）**：① 第三个查法规面板由
  「法规检索」更名**条文检索**（与首页「关键词检索」一字之差易混；它做的是全库条文
  全文检索——导航、页头、面包屑与 README/规范同步，术语表加更名行，契约测试锁旧名
  不得回流）；② 首页搜索命中 20 条封顶时如实显示并给「到条文检索查看全部 →」出口
  （带关键词跳转检索，封顶不再长成死路）；③ 地域标引批量处理执行按钮默认锁定、
  进面板即重锁、「先看看会影响多少条」有可处理条目才解锁，省份/结论条件改动即作废
  重锁——「先干跑再执行」如实反映在按钮状态上（AGENTS.md 人工复核纪律）；
  ④ 更新包导入终态跟踪并入统一任务轮询（`renderTasks` 一处产出回显，不再每轮
  导入自开计时器）。冒烟补「封顶出口/批量锁定」三条断言，`TestAsyncFeedbackGuards`
  同步扩展。

- **交互评审修复（异步反馈与按钮状态纪律）**：① 按条件筛选取列加进行状态与竞态
  守卫——`loadLaws` 发起即在面板头计数区如实报「正在取列…」（不再让界面停在旧
  列表上让人以为筛选没生效），并以 `lawsSeq` 序号丢弃迟到的旧响应（关键词防抖、
  分面连点不再随机覆盖新结果）；② 离线更新包导入按钮默认锁定，仅在「校验通过且
  来源可信」后解锁（Go 侧 `PackVerify` 返回「校验通过（来源可信…）」判定；来源未
  受信与校验失败均保持锁定并如实回显），`PackVerify` 绑定调用补 try/catch——不再
  静默失败；③ 「按我的位置」流程抽为 `locateFlow`，进行中锁定按钮防重入（授权
  等待最长一分钟不再可连点）；④ 无障碍：`#toast` 带 `role="status"`/`aria-live`，
  两个面板头计数带 `aria-live`——异步反馈不再对读屏用户完全静默。新增契约门禁
  `TestAsyncFeedbackGuards`；冒烟补「取列忙态」「导入须先校验/校验通过才解锁」
  三条断言。规范同步 docs/design-ui-language.md（反馈就地给出、门禁十一条）。

- **多法域 · 第一、二步（数据模型 + 界面如实展示）**：schema **v7**——law 新增法域列
  （CN=中国 / EU=欧盟 / US=美国，空=法域未标注），效力等级名单扩展美国五级（美国宪法/
  联邦法律/联邦规章/行政命令/联邦条约）；旧库打开自动迁移（改约束重建表，迁移前自动备份），
  存量按效力等级/ELI·CELEX 回填法域（欧盟→EU，其余→CN，回填口径如实注释）。
  写路径装配：入库器按效力等级推导法域（判不出留空不瞎猜），欧盟通道显式落 EU，
  美国联邦各级纳入「名称前缀≠地域」护栏。库总览新增「法规库分法域」：中国/欧盟/美国
  三行恒常给出，0 必须如实显示「尚未收录」并给补救指引（欧盟通道现为命令行、美国
  通道尚在建设中）。按条件筛选新增「法域」分面（未标注单独成桶，计数与列表同源联动）。

- **多法域 · 第五步（库总览法域联动重排）**：分法域区块与其下的法规构成原先各说各话
  （法域三行独立、构成条不分法域混排，欧盟条目在构成中不可见）。现按同一口径联动：
  法规构成按法域分组（中国/欧盟/美国恒常三组——空组如实「尚未收录」，有部数无留证
  原文如实说明）；分法域行升格为下钻入口（点击带法域筛选进浏览页，行内给出该法域
  待复核条数）；「各等级的精确数字」表增加法域列。Go 侧 `Status` 的 `by_level` 带
  法域、`juris` 带待复核（与总待复核同口径）。契约测试与冒烟补联动断言
  （bar-group 分组、data-juris 下钻、精确表法域列）。

- **多法域 · 第六步（分法域与构成合并为一个区块）**：第五步后复盘截图仍见两处重复
  （法域行与构成组各说一遍法域，欧盟/美国块间大段空白）。合并为「法规库分法域与
  构成」单区块：一个法域一个块——块头 = 法域名 + 部数 + 该法域待复核 + 下钻入口
  （未标注桶映射浏览页 none），块体 = 该法域按效力等级构成条（全局归一跨法域可比）。
  诚实展示补强：`JurisCount` 增加条文数——0 条文的法域不得说「均已复核」（空话），
  如实「尚无留证条文」；极小等级色块至少 3px 可见（数值仍以右侧计数为准）。
  三法域块改**并列多列**（用户建议）：列宽随数据状态——恰好一个法域有构成条时
  该位置占宽列（现为 solo-1），两个及以上有构成条时自动等宽（欧盟/美国条文进来
  后宽度跟上）；块间竖线分隔，窄屏（<1100px）一律回落单列堆叠。
  「最近获取记录」「最近复核记录」不再独立成区，**归入所属法域列**——每个法域
  一个完整档案（计数 → 构成 → 最近动态）：获取记录按渠道映射法域
  （govcn/govgz/govlocal/govlist/batch→中国，cellar→欧盟，us-govinfo→美国，
  判不出如实留空不默认归中国），复核记录经 条目→法规 真实联查法域；
  空列如实「暂无获取记录/暂无复核记录」。复核动态改显法规名称（原只显条目编号）。
  「各等级的精确数字」也不再全局一张表：折叠明细**归入本法域列**（与占比条同批
  数据，就地可对账），无条文法域不出空表。

- **桌面端开发模式（热更新）**：新增 `desktop/wails.json`（纯静态前端：无 install/build
  步骤，`assetdir` 直读 `frontend/dist`），`make dev-desktop` 即 `wails dev`——前端
  HTML/JS/CSS 改动即时热重载窗口，`desktop/` 下 `.go` 改动自动重编译重启，devtools
  自动开启，并可经 `http://localhost:34115` 浏览器调同一应用；dev 自动带 `-data ../data`。
  此前开发只能改一次跑一次 `go build -tags desktop,production`（前端 go:embed，无热更）。
  dev 产物（`desktop/build/`、绑定探测产生的 `desktop/data/`）已入 .gitignore；
  发版门禁仍以生产构建为准，README 补「桌面端开发模式（热更新）」小节。

- **多法域 · 第三、四步（美国源核实 + 采集通道骨架）**：新增 `docs/sources-us.md`
  （2026-10-31 实网核实：govinfo 批量目录对自动化开放并公布 bulkdata sitemap；
  eCFR 网页 CAPTCHA 墙、开发者 API 为官方程序化入口但 robots 禁全文端点——规章现行
  全文改走 govinfo ECFR 批量包；uscode.house.gov 批量页 403，未证实前不开采集；
  USCODE 无批量包，联邦法律以 Statute Compilations（beta）承载）与
  `docs/design-multi-jurisdiction.md`（法域模型、美国层级表、写路径纪律、界面口径、
  包分发与通道分阶段）。骨架落地：`ingest.USGovinfo`（批量清单 sitemapindex 拉取——
  robots 前置 fail-closed、限速下限 2s 不可绕过、原始留证落 incoming/ + SHA-256、
  每次访问进 import_log、空清单如实失败）+ `openlaw-us` CLI（显式触发，只做清单
  拉取与留证；全文解析入库未开通并如实拒绝）。

- **基础包/增量包 · 第三步（远程安装）**：桌面端「初始化法规库」改为官方数据包目录
  优先：「刷新官方目录」（GitHub Releases，只有按下才联网）→ 按地域的基础包与按日期的
  增量包勾选 → 「安装勾选的数据包」单槽任务串行安装（基础包在前、增量包按日期；
  每包过目录验签 + 归档哈希复核 + 包级来源验签三道闸；中断如实保留已装部分，重跑幂等
  续装）。离线更新包导入与官方渠道逐条获取降为折叠兜底。官方发布公钥未内置（未发版）
  时目录按「来源不可信」如实拒收——门禁不因未发布而放宽。发版流水线见 release-process.md。

- **基础包/增量包 · 第二步（归档与目录）**：包可归档为单 zip（`openlaw-pack archive`，
  zip 根=包内容；解包拒绝越界路径与覆盖已有文件）；新增签名目录 `index.json + index.sig`
  （`openlaw-pack index / index-verify`）：目录用与包相同的 Ed25519 密钥签名、公钥必须命中
  受信名单，条目身份取自包内已签名 manifest（目录不得伪造包身份），旧整包（无 pack_id）
  不得进目录。下载通道与桌面接线为下一步。

- **基础包/增量包 · 第一步（包模型 v2 + 安装台账）**：更新包 manifest 新增可选身份字段
  `pack_id/kind(base|delta)/regions/since/until/doc_count`（随签名保护，旧包照常读取 = 旧整包）；
  `openlaw-pack build` 支持按地域（`CN`=国家级、区划码前缀）与发布日期窗口切分，且只复制
  清单引用到的文件——增量包体积正比于内容。数据库新增 `pack_log` 安装台账（schema v6，
  加法式，迁移前自动备份）。导入改为幂等：台账已装完的包整包跳过；重复条目哈希一致则跳过
  （增量包可安全重放），不一致 = 冲突中止转人工（禁止覆盖原始层）；`import` 如实汇报
  导入/跳过条数。桌面端导入任务同步如实汇报。

- **维护入口钉在侧栏最下方**：「维护法规库」按钮改排在左列末尾，样式以
  `margin-top: auto` 顶开筛选栏以下的剩余空间——不再跟在筛选 chips 后面；顺带移除
  已无脚本写入的空壳 `#side-foot`（其发丝分隔线也消失）。门禁补两条断言：DOM 上
  入口必须位于筛选栏之后、样式必须给出 `#nav-maintain` 的 margin auto 钉底。

- **查询与维护完整互斥切换**：进入维护工作区时主导航整套收起（「查法规」组头 +
  关键词检索/按条件筛选/法规检索）、「维护法规库」底部按钮也收起，左列只剩维护子导航
  （首位「返回查法规」为唯一出口）；回到查询后维护子导航整套收起——左列任何时刻只有
  一套导航，不再两套并排。冒烟新增「两套导航完整互斥切换」断言，契约测试要求主导航项
  （`#nav-group-main/#nav-home/#nav-browse/#nav-search`）与 `MAIN_NAV` 在位。

- **修复：收起的维护子导航显示在常规界面上（hidden 属性不生效）**：`.nav`/`.nav-group`
  自带 `display: flex`，作者样式恒胜浏览器 UA 的 `[hidden]{display:none}`，带 `hidden`
  属性的维护子导航项原样显示——主导航里混进整套维护项（旧「专业模式」项同样受此潜在
  缺陷影响）。样式层补全局 `[hidden] { display: none !important; }`；门禁补回归断言
  （style.css 必须给出该规则，缺失即失败）。

- **桌面端工作区拆分 · 独立维护入口与空库初始化引导（撤除公众/专业模式）**：主导航只留
  「查法规」（关键词检索 / 按条件筛选 / 法规检索）；全部维护功能（库总览 / 智能审核 /
  地域标引 / 获取最新法规 / 离线更新包）收进独立维护工作区——只经左列底部「维护法规库」
  入口（`#nav-maintain`）进入，进入后左列换出维护子导航（含「返回查法规」出口），维护区内
  面包屑根改报「维护法规库」，工作区选择持久化（`ol-ws`）；原「公众/专业模式」切换控件
  移除。新增「初始化法规库」面板：启动确认库为空（`Status` 可读且法规数为 0；读不到不算
  空库——未知 ≠ 0）默认落这里，如实报「0 部法规」，给两条获取路线（导入离线更新包 /
  从官方渠道获取——只指路不重复控件）、智能审核通道状态（未配置给指引不阻塞），库仍为空时
  「开始查法规」禁用；首页空库时搜索框下一行提示 +「去初始化法规库」。离线更新包控件从
  「获取最新法规」的高级设置折叠升级为独立 `#panel-pack` 面板（导入控件唯一落点，
  `#panel-collect` 内不得再现），导入任务结束如实回显并刷新本机计数。门禁同步：
  `ui_contract_test.go` 新增工作区 / 初始化 / 更新包唯一落点契约（模式控件回流即失败），
  `wiring_smoke.mjs` 桩元素补 id（面板显隐断言此前在桩内恒失效）并新增空库开关与
  维护工作区断言。

- **桌面端三栏重构 · 智能审核面板取代人工复核队列**：界面改为三栏——左列导航 + 筛选栏
  （仅「按条件筛选」展开）、中列面板与列表、右列共享详情（原文 / 条文核对 / 例外详情，
  阅读控制挂详情头，默认收起点选展开；窄窗口下先收窄再改浮层）。「人工复核」面板由
  「智能审核」取代：统计与徽章三口径如实分列——智能体确认（`.badge.agent`）/ 人工确认
  （`.badge.human`）/ 历史确认（来源未记录，中性徽章，不得冒充前两者）；拿不准的进
  例外队列，人工在右列一键确认/驳回（署名固定「本机用户（人工纠正）」、结论依据必填、
  进复核记录）；审核任务经单槽 TaskManager，进度白话回显、随时可取消。技术操作退出
  常规界面：复核人/批量落判控件、数据包路径手输（改系统文件夹选择器）、构建签名包、
  重载缓存按钮移除（构建与批量留 CLI）；限速、起始页、连续空白页等护栏参数由程序
  固定。门禁同步：`ui_contract_test.go` 新增三栏 + 智能审核契约（旧控件回流即失败），
  `wiring_smoke.mjs` 改跑智能审核路径。

- **双智能体自审核（schema v5 · agent 包）**：「人工复核」改为「双智能体自审 → 人工只
  纠正例外」（设计成文 docs/design-agent-review.md）。分类智能体（效力等级/发布机关/
  公布日期/地域建议 + 置信度）与核对智能体（比对原文与著录元数据，裁决 confirm/escalate）
  串行执行；两项置信度都达门槛（0.85）才自动确认——调用失败、输出不合格式、置信度不足
  一律转人工（fail-closed）。默认离线：通道须显式配置 OpenAI 兼容接口
  （OPENLAW_LLM_ENDPOINT/KEY/MODEL），未配置一律拒绝任务。schema v5 加法式：
  document +confirm_source（agent/human；空=历史来源未记录），新表 agent_review 每次
  审核留痕（两智能体原始 JSON 结论、置信度、模型名）。落判仍经 ingest.Confirmer 同一
  runner（新增公开 Judge 与 LoadPending），review_log 必留痕；reset 回 pending 清空来源——
  「未复核」不得携带已确认痕迹。测试：agent/review_test.go 桩 Chat 离线覆盖门槛降级、
  解析失败转人工、留痕落表、中断保留；store/migrate_test.go 核对 v4→v5 真实加法式链路
  （迁移前自动备份）。
- **界面语言与渐进披露规范（成文）**：新增 `docs/design-ui-language.md`——用户可见文案的
  三条硬规则（目标语言、渐进披露、诚实展示）、主视图禁止清单（SQL/LIKE 通配符、命令行参数
  与环境变量名、URL/端口、ISO UTC 时间戳、schema 版本号与数据目录路径）、术语替换表
  （去复核→查看待复核条目、采集与更新→获取最新法规、抓取→获取、（未标注）→效力等级未标注、
  `成功 0 · 失败 N`→如实说明本轮没有新增内容）与三个页面的信息层级要求。AGENTS.md 增加引用：
  违反它属于设计缺陷，不是文案偏好。据此重做「库总览」「人工复核」「数据采集与更新」三页
  （见后续条目）。
- **界面规范落地 · 库总览页**：按 `docs/design-ui-language.md` 重做。行动条由「36,109 条新条目
  等待人工复核 / 去复核 → / 采集与更新 →」改为处境 + 目标动作：「法规库中有 36,109 条内容
  尚未经人工复核，引用前请以官方原文为准」+「查看待复核条目」「获取最新法规」；统计卡
  「待人工复核」→「待复核」；「覆盖情况（按效力等级）」→「法规构成（按效力等级）」；
  效力等级空值「（未标注）」→「效力等级未标注」（Go 侧四处 SQL 默认值同步）；
  「最近采集记录」→「最近获取记录」，ISO UTC 时间戳改为本机时间显示（原始 UTC 留在 `title`
  供核对），`成功 0 · 失败 1,361` 如实渲染为「本轮没有新增内容 · 失败 1,361 条」；
  两处空态给出下一步指引；「语料目录：data（来源：命令行 -data）」与 schema 版本号移出主视图，
  收进页尾「技术信息（数据存放位置 · 数据格式版本）」折叠；侧栏底部「数据库版本 4」改为
  「本机法规库 · 28,952 部」（启动即取，不再只在进过总览后才显示）。
- **界面规范落地 · 人工复核页**：按三步层级重做——「第一步 · 找到要复核的条目」
  （查找框 +「载入待复核条目」）→ 原文与复核记录 → 「第二步 · 写下结论并署名」
  （复核人 / 结论依据 / 确认这条 / 驳回这条 / 退回重新复核）；批量复核收进折叠区，
  条件不再让用户手写通配符：来源改为**真实来源名下拉**（新增 `main.App.ConfirmSources()`
  读侧方法，实测语料给出 3 个来源：flk 批量下载 30,859 条、国家规章库 3,945 条、
  地方政府官网 1,305 条待复核），效力等级改为按实际收录分布生成的下拉。
  库层配套：`ingest.BulkFilter` 新增 `Source`（来源名精确匹配），桌面端批量改走精确匹配，
  `gov.cn%` 这类串按字面处理（命中 0）；复核记录里的条件改写成一句人话
  （`条件: 来源="…"，效力等级="…"`）。前端补两道门禁：未先干跑不得执行、
  干跑为 0 条不得执行；未填复核人与结论依据在前端即拒绝（库层同样强制）。
  文案：「来源提示」→「需要留意的来源情况」、「队列 N 条（最多显示 300）」→
  「已载入 N 条（一次最多显示 300 条）」、条目行标明「条目编号 … / 来源：…」，
  空态给出下一步做法。测试：`ingest.TestConfirmBulkSourceExact`（精确匹配、通配符按字面、
  不存在来源命中 0、审计记录白话条件）、`desktop.TestQueueStatsAndBulkPreview`
  改测精确来源名 + `ConfirmSources` 分布。
- **界面规范落地 · 获取最新法规页**（原「数据采集与更新」，导航与页面标题同步改名）：
  状态卡「尚未抓取」→「尚未获取」并说明「本机还没有这个来源的法规」，时间显示本机时间；
  表单按常用/高级分层——常用只留获取来源、目录清单、本次条数、先试取，
  每条间隔（不少于 2 秒）、翻页间隔（不少于 2000 毫秒）、起始页、连续空白页等参数进折叠，
  并在折叠里写明护栏下限不得调低；「抓取通道/本次上限（0=全部）/试采/含地方政府站点」改为
  「获取来源 / 本次获取条数（0 = 不限）/ 先试取（只保存原文，不写入法规库）/ 同时获取地方政府网站」；
  目录清单缺失时给出下一步做法而不是「未找到已导出清单文件」。BrowserOS 指引拆两层：
  `browser.Guidance` 改写成可照做的中文步骤（不再出现端点 URL、`-endpoint`、环境变量名），
  技术写法移到新增 `browser.GuidanceTech`，经 `BrowserStatus().technical` 只显示在
  「技术细节」折叠；任务记录时间改本机时间，参数回显串只挂 `title`。
  高级设置区文案统一「数据存放位置」「数据格式版本」。测试：
  `browser.TestGuidancePlainLanguage`（白话指引不得含端点地址/参数名/环境变量名，
  且必须声明不得降级获取）、`desktop.TestBrowserStatusAndGovcnLists` 断言 `technical` 非空。
  术语收尾：公众模式「数据来源与使用说明」与引用格式里的「抓取」→「获取」
  （「获取自官方网站」「获取留证」），全库界面不再出现「抓取」。
- **界面规范一致性收尾 · 地域标引页**：同类措辞同步——「批量落判」→「批量处理」
  （AGENTS 要求 UI 用「确认/驳回」，不用内部词「落判」）、「先查看影响范围」→
  「先看看会影响多少条」、「执行（须复核人+依据）」→「执行批量处理」、
  「载入队列」→「载入待复核条目」、查找框改「按法规名称、条目编号或制定机关查找」、
  标注来源徽章「人工落判」→「人工确认」；批量提示改写成「一次最多处理 500 条；
  预览与执行之间条目有变动即中止，请重新预览」，中止信息说明原因而不是只说「请重新预览」。
- **产品自称与内部说法清理（开发期旧称退场）**：窗口标题与 macOS 打包显示名
  （`CFBundleDisplayName`）统一为产品名「开源法律法规数据库」（`desktop/main.go` 新增
  `AppTitle` 常量，打包脚本沿用同一 plist），启动日志「语料目录 / 打开语料失败」改
  「法规库数据位置 / 打开法规库失败」。错误与提示文案同步：`store` 版本协商
  （「语料 schema_version=…」→「法规库数据格式版本 schema_version=…」，两条出路改说
  「兼容数据包」「升级法规库数据」）、`desktop` 来源版本提示（「旧语料包无 producer_version」→
  「较早的数据包未记录来源版本」）、`sdk` 无命中提示（「确认语料范围」→「确认法规库收录范围」）、
  `openlaw-check` 的 `-license`/`-attribution` 帮助文本、`openlaw-region` 的人工复核提示
  （「在语料中不可靠…面板落判」→「在现有数据中不可靠…面板确认或驳回」）。
  `.vscode` 调试配置名同步。新增门禁 `desktop/title_test.go`：窗口标题必须是产品名且不含
  「语料」，打包显示名必须与窗口标题一致，用户可见文件（含打包脚本与前端）不得残留旧称。
  `docs/design-ui-language.md` 新增「产品自称」条：「语料」仅限代码、文档与数据文件名里的
  数据层内部术语，不得进入 UI 与 CLI 提示。历史 CHANGELOG 条目按当时事实保留。
- **界面重构（按 `docs/design-ui-language.md` 重做视觉与结构，非文案改动）**：
  ① 样式层重写为设计系统——语义令牌（`--bg/--panel/--ink/--muted/--line/--acc/--ok/--warn/--bad`
  与间距/圆角/阴影令牌），去掉网格线与硬边框堆叠，层级改由字号与间距承担；
  新增深色模式（`prefers-color-scheme` 与手动切换 `html[data-theme]` 两条路径共用同一套令牌），
  侧栏页脚新增「界面外观」切换（跟随系统 / 浅色 / 深色，选择持久化）。
  ② 每个面板加页头（`.page-head`：标题 + 一句话处境说明），主行动紧随页头；
  地域标引页把「给出结论」从顶部工具条移到列表之后，与「先选条目再署名」的实际顺序一致，
  批量处理收进折叠；获取页与复核页的分区标题补上说明性副标题。
  ③ 侧栏承载实时状态：导航项挂待复核计数（`#cnt-confirm`）与机器建议计数（`#cnt-region`），
  获取任务运行时点亮 `#dot-collect`；计数用紧凑写法（3.6 万）并把精确条数挂 `title`，
  读不到或确实为 0 时清空而不留旧值（诚实展示纪律）。
  ④ 库总览的法规构成由纯表格改为堆叠占比条（`#ov-bars`，段长按条目数比例、按最大等级归一），
  精确数字收进「各等级的精确数字」折叠；FTS5 结果仍不重排序。
  ⑤ 新增门禁 `desktop/ui_contract_test.go`：类名必须有样式规则、每个面板必须有页头、
  技术字样不得出现在 `<details>` 之外、深色令牌与 `data-theme` 切换必须存在；
  新增无浏览器接线冒烟 `desktop/frontend/wiring_smoke.mjs`（`TestFrontendWiringSmoke` 调用，
  桩化 DOM 与 Go 绑定后真实执行 api.js + app.js，核对侧栏计数、占比条、任务状态与诚实文案
  确实产出；本机无 node 时跳过并如实标注）。
  所有 `id` 与 `app().Method(...)` 调用保持不变（`binding_test.go` 仍核对 117 个 id）。

- **筛选归位 · 多维筛选与分面计数（地区从侧栏挪回筛选层）**：侧栏的整套地区控件
  （地区状态、省/市下拉、应用/不限、获取我的位置、试判定与说明）从导航栏移除——它是
  定位法规的手段，不是全局开关；侧栏只留一行状态（`#side-region`，仅在设了地区时出现）。
  「按目录浏览」改名「按条件筛选」并改为**两模式共用**（专业模式此前无法按维度定位条目）。
  Go 层新增 `LawFilter`（效力等级/复核状态/来源/公布年代/地区/名称）与
  `main.App.BrowseLawList` / `main.App.BrowseFacets`：分面计数走 SQL，口径为
  「其余维度已生效、本维度不限」（选中后仍可改选），列表与计数共用同一 `browseWhere`；
  公布年代按十年一档分桶，公布日期缺失单独成桶；地区只按已标注区划码分组，
  未标注数量由 `Unlabeled` 单独给出。旧签名 `BrowseLaws`/`BrowseStats` 委托新方法，
  不另起 SQL。前端筛选栏（`.filters`/`.fchip`）每个可选值挂计数、计数为 0 禁点、
  当前筛选回显成一句白话（「当前筛选：类别 行政法规 · 地区 北京市」），名称关键词停手
  400ms 即时联动；地区维度芯片按省选择（省级含下辖），省/市下拉保留（可细到地级），
  「按我的位置」与应用地区即套用该筛选。诚实展示：未标注区划码的条目按名称中的地名匹配
  （`#f-region-note` 说明数量），效力等级/来源未记录的条目不参与该维度筛选（脚注声明）。
  专业模式「法规检索」改为对命中结果就地收窄（等级、复核状态两组芯片，计数按本次命中统计，
  并声明全文检索不重排序）；公众首页类别卡改为筛选入口（点「部门规章」直接带筛选进浏览页）。
  测试：`desktop.TestBrowseFacetsLinkage`（跨维度联动、本维度不被自身收窄、列表与计数同源、
  缺失单独成桶）、`desktop.TestBrowseFacetsRegionAndSource`（省级码前缀含下辖、来源精确匹配、
  关键词+年代组合）；门禁新增 `desktop.TestBrowseFilterRailIsPrimary`（侧栏不得出现筛选控件、
  浏览面板五个分面容器齐备、前端必须同时调用 `BrowseLawList` 与 `BrowseFacets`）；
  接线冒烟新增「筛选前后总数联动 / 分面给出计数 / 筛选回显为白话 / 未标注地区如实说明 /
  检索命中可就地收窄」五项断言，并修一处冒烟桩缺陷（绑定桩丢弃实参，导致带参方法从未真正联动）。
- **桌面端界面范式对齐 · 顶栏、图标、面板头与可折叠分面**：对照成熟桌面端（Oleafly 的
  shadcn 中性令牌 + 图标工具条 + 可折叠分区）补齐四类结构，全部走既有语义令牌，不改数据口径。
  ① **顶栏**（`#topbar`）：面包屑给出当前位置（浏览页还把当前筛选摘要接在后面），右侧常驻
  本机法规库总数、待复核提醒（为 0 时收起而不是显示 0）、进行中的获取任务、当前地区与
  外观／密度图标工具；状态从侧栏上移，任何面板都可见。侧栏退回纯导航：移除
  `#side-region` 与「界面外观」按钮，底部只留一行白话状态（数据最近更新 X 月 X 日），
  深色重块改为浅色 + 发丝分隔 + 大写微标题分组 + 计数徽标 + 选中项左侧强调条。
  ② **图标系统**：`app.js` 集中 `ICON_PATHS` + `applyIcons()`（HTML 只写 `data-icon`），
  导航项、分面组头、面板头、工具按钮统一 16px 线性图标、跟随前景色；图标只承载识别，
  结论仍是文字与数字。③ **面板头**（`.pane`/`.panehd`）：浏览与检索的列表列、原文列各有
  其主，面板头如实报「显示 300 / 共 28,952 部」（取列上限此前不可见），原文列头挂阅读
  控制（字号六档 `--read-size`、行宽宽/窄，与密度 `html[data-density]` 一并持久化）。
  ④ **可折叠分面**：五个维度各带组头（chevron + 微标题 + `已选 X`／`N 项` adornment，
  `aria-expanded`/`aria-controls`），折叠状态持久化（`ol-fgrp`）；公布年代、来源默认收起并
  只列前 6／5 项，其余「显示全部 N 项」展开——此前筛选栏是一整列平铺胶囊，年代 11 行最长。
  ⑤ **条目行降噪**：已知值排一行，缺失合并成一个「未标注 N 项」标记（缺什么、去哪补挂在
  `title`），不再每行重复「效力等级未标注 · 地域未标注 · 发布机关未标注」三遍；待复核条目
  加左侧强调条。⑥ **窄窗口**：三栏在 1180px／860px 处退化为两栏、单列，筛选栏不因此搬回侧栏。
  顺带修一处缺陷：字号档位回退逻辑用 `Math.max(0, indexOf(...))` 把「未记录」压成最小档，
  现改为按默认档（15.5px）。测试与门禁：新增 `desktop.TestTopbarCarriesContextAndStatus`
  （顶栏先于面板、状态与工具都在顶栏、侧栏不得另起一套）、
  `desktop.TestNavAndPanesUseIconChrome`（导航与面板头带图标声明、图标由脚本注入）、
  `desktop.TestFacetGroupsAreCollapsible`（五个组头 + adornment + 折叠持久化 + 显示全部）、
  `desktop.TestRowMetaMergesMissing`（缺失合并成一个标记，禁止逐字段重复）；接线冒烟新增
  顶栏状态、面包屑、分面组头已选项、长维度默认收起与「显示全部」、面板头列出/共计、
  缺失标记、待复核强调条、检索面板头、紧凑模式与字号档位、「显示偏好不改取列条件」等断言，
  并让冒烟在任一断言为 false 时以 `SMOKE_FAIL` 退出（此前只打印不判负）。
- **浏览取列顺序修正（缺失不再占满第一眼）**：`BrowseLawList` 此前按
  `ORDER BY effect_level, name` 取列——SQLite 把 NULL 排最前，实测本机语料（28,952 部，
  其中 1,123 部未标注效力等级）默认首页 300 条**全部**是未标注条目，第一眼只见缺失。
  现改为 `browseOrder`：`(effect_level IS NULL), effect_level, name`，未标注的排在已标注之后，
  并在筛选栏脚注声明「排在列表最后（只影响顺序，不影响可见性）」；缺失仍在行内如实标出。
  新增 `desktop.TestBrowseLawListOrdersUnlabeledLast`（未标注排末位且保留诚实默认值、
  已标注条目之间顺序不变、等级过滤不受影响）。



- **地点定位 · 第 1 段（离线区划层与名称推导）**：新增 `geo` 包——内置 34 个省级
  与 346 个地级行政区（地级市/自治州/盟/地区/直辖县级市）及其**近似中心点**
  （按公开资料人工整理，可能偏差 10~30 km，非官方测绘成果；代码注释与测试如实
  声明精度边界）。`Nearest(lat,lng)` 纯离线就近判定并返回中心点距离作为置信提示
  （不联网、不做 IP 定位）；`MatchPrefix` 名称前缀最长匹配，同级并列取上级。
  新增 `parse.InferRegion`：按法规名称保守推导地域（省级/地级两条规则，判定不出
  一律留空，绝不猜）。测试：区划码与名称唯一性、父级完整性、坐标合理范围、
  就近判定（上海/湘西/喀什/大兴安岭等）、非法坐标如实拒绝、名称推导不误判
  国家层面法规与县级市。

- **地区试判定（定位被拒时的可用通道）**：macOS 裸二进制（无 `Info.plist` 定位声明）
  下 webview 一律回「已拒绝授权」，实测确认。新增 `main.App.LocateFromRegion(code)`：
  把选定行政区的中心点当作位置，跑**与真实定位同一条**离线就近判定链路，来源记为
  `trial` 并在说明中写明「试判定 · 非真实定位」，与 `auto`（真实坐标）严格可区分、
  不得混同；未选地点或未知区划码如实拒绝且不改动已有地区。侧栏加「按选定地点试判定」
  按钮与说明文字。测试：来源标记、说明文案含「非真实位置」、省级试判定落到下辖地级
  （证明同一判定链路）、失败不改偏好、`auto` 与 `trial` 不混同。
  另修前端一处自造函数引用（`reloadViewing` 未定义）——绑定与 DOM 门禁都覆盖不到
  这类错误，已补实现并逐个核对该模块引用的标识符。

- **地点定位 · 第 2 段（桌面接线）**：`main.App` 新增 `RegionOptions`（省→市两级
  列表）、`CurrentRegion`、`SetRegion`（手动选择/取消，非法码拒绝）、
  `LocateFromCoords`（浏览器经纬度 → 本机离线就近判定，误差距离如实回传）、
  `BrowseStats`（命中数 + 其中「地域未标注」数）；`BrowseLaws` 增加 `region` 参数
  （选省级时自动含下辖地级与「××经济特区」别名，可复现的名称前缀过滤，非重排）。
  侧栏新增地区栏（获取我的位置 / 省·市下拉 / 不限地区），浏览页新增「仅本机地区」
  开关与统计行，法规行显示推导地域或「地域未标注」。偏好存 `meta`（经 Go 读写）。
  补「××经济特区」命名别名规则后，真实语料实测覆盖率：law 24,033/28,952（83.0%）、
  地方类 24,030/25,009（96.1%）——其余如实显示未标注。macOS 裸二进制下 webview
  可能拒绝定位授权，此时提示走手动选择（见 docs/deploy.md §9）。
  **尚未做**：全文检索按地域过滤；地点标引写路径（`law.region_code` + 人工落判）。

- **地点定位 · 第 3 段（macOS 真实定位：.app 打包 + 授权 shim + 语料目录解析）**：
  实测确认裸二进制下 webview 一律回「已拒绝授权」，且 Wails v2.17 的 darwin 前端
  不含任何定位授权回调（模块内 grep `CLLocation` 无命中）——光加 plist 不够。补齐两块：
  ①`packaging/macos/`：`Info.plist`（`NSLocationWhenInUseUsageDescription` 等定位用途
  声明，文案如实写明不联网/不上传）+ `build-app.sh`（组装 bundle、ad-hoc 签名、
  `plutil -lint` 与 `codesign --verify` 自检；`TAGS=` 可产出带控制台的实测变体）；
  ②`desktop/location_darwin.m` + `main.App.RequestLocationPermission`：仅在用户点
  「获取我的位置」时申请 WhenInUse 授权（弹窗异步，最多轮询 10 秒），把「已授权/
  已拒绝/受限/未应答/缺 bundle 声明/平台不支持」逐项回传原因与出路，绝不谎报授权。
  新增 `desktop/dataresolve.go`：语料目录按 `-data` > 环境变量 `OPENLAW_DATA` > 随程序
  位置 > 当前目录解析，来源写入启动日志与「库总览」——`.app` 从访达启动时工作目录是
  `/`，不解析就会静默新建空语料库（违反诚实展示纪律）。实测：CWD=`/` 下启动 .app，
  日志显示「语料目录：…（来源：随程序位置）」，`lsof` 确认打开的是真实语料库；
  LaunchServices 身份 `com.github.futuremeng.openlaw`，ad-hoc 签名满足 Designated
  Requirement。**待人工确认**：系统弹窗点「允许」后 webview 是否回传坐标（机器无法代答）。
  新增门禁 `desktop/bundle_test.go`：plist 必备键、用途声明须含「不联网/不上传」、
  `CFBundleExecutable` 与脚本复制的可执行名一致、脚本必须签名自检；
  `TestShellVarFollowedByCJK` 抓「`$VAR` 后紧跟中文」——实测踩过（`$TAGS；` 被 bash
  并入变量名，`set -u` 下脚本直接退出）。另如实记录：CoreLocation/Foundation 带入重复
  `-lobjc`，链接期有无害提示，压制需 `CGO_LDFLAGS_ALLOW`（与「构建不依赖外部环境变量」
  冲突），故保留。
- **修复（定位链路：三处根因逐条由系统日志查实，非推测）**：
  ① `.app` 未注册进 LaunchServices——locationd 报「The given bundleId or bundlePath
  is not a plugin or an app」+「identity unverified」，身份解析不了就不弹授权窗；
  `build-app.sh` 现执行 `lsregister -f` 注册产物。
  ② 绑定调用里不得阻塞——绑定路径占住主线程，而 `CLLocationManager` 只能在主队列
  工作，在 Go 侧 sleep 轮询等弹窗会把主队列饿死（弹窗与回调都不出现）。改为
  「发起即返回 + 前端轮询」，新增只读绑定 `LocationPermissionStatus`。
  ③ **WKWebView 不转交坐标**——Wails v2.17 未实现
  `webView:requestGeolocationPermissionForFrame:decisionHandler:`：日志显示系统侧已
  `AuthorizedAlways`，前端 `navigator.geolocation` 仍收到 `PERMISSION_DENIED`。
  因此坐标改由原生 CoreLocation 取得（`location_darwin.m` 单次定位 + 状态缓存，
  新增绑定 `StartLocationFix` / `LocationFixStatus`），webview 位置接口降级为
  非 macOS 平台的后备路径。
  另：实测包与正式包不得共用 bundle id（实测 `lsregister -dump` 同一 id 命中两个
  `.app`，TCC 身份随之含糊），`build-app.sh` 现支持 `BUNDLE_ID` 覆盖并写回 plist，
  已门禁化。
- **数据模型 v4 · 地域标引第 1 步（列 + 迁移前自动备份）**
  **原因**：F3 需要可复核的法规地域标识；而 `docs/release-process.md` 承诺的「数据模型变更先
  自动备份 db」此前**只有承诺没有实现**（全仓 grep `backup` 仅命中私钥提示）——先补机制再改结构。
  **影响范围**：`store`——`SchemaVersion` 3→4；`law` 加法式 5 列（`region_code`/`region_source`/
  `region_rule`/`region_reviewer`/`region_reviewed_at`，刻意不加 CHECK、不重建表）+ 新表
  `region_log`（law 级审计，与 doc 级 `review_log` 并列不复用）+ 3 个索引；新增 `store/backup.go`：
  `Open` 写路径在结构迁移前 `VACUUM INTO` 落 `data/backups/openlaw-v<旧版>-<UTC>.db`，
  **备份失败即中止迁移**（原库不动）；版本一致或空库不产备份。`SchemaMin` 保持 `"3"`：
  只读消费方读 v3 语料不被迫升级，缺地域列即显示「地域未标注」。
  真实语料已升级并核对：28,952 法规 / 36,109 文档 / 1,367,161 条文 / 55,930 导入日志 /
  36,115 校验日志逐表计数与迁移前快照**完全一致**，FTS 1,367,161 条完好；`region_code`
  已标注 0 条（本步只让列就位，不写任何值）。2.0 GB 库实测：备份 + 迁移 1 分钟内完成，
  备份落盘后结构变更 1 秒内完成（加法式 `ALTER` 只改元数据）。
  **回滚方式**：停应用 → 用 `data/backups/openlaw-v3-20261029T121439Z.db` 替换 `db/openlaw.db`
  （已验证该快照 `schema_version=3`、无 `region_code` 列、无 `region_log` 表、28,952 法规可读）。
  测试：`store/backup_test.go`（备份确为迁移前快照 / 备份目录不可写时中止迁移且原库分毫未动 /
  未迁移不产备份 / 路径含单引号仍安全 / 转义单元断言）与 `TestMigrateV3ToV4`（旧数据保留、
  新列可写且机器建议不带署名、`region_log` 外键与 action 枚举生效、重复打开幂等）。
- **文档（地域标引写入路径 F3 设计检查点）**：新增 `docs/design-region-write.md`（状态：待批准）
  ——schema v4 加法式列 + law 级 `region_log` 审计表、机器建议与人工落判边界、`openlaw-region`
  默认试采 + `-apply` + `-undo`、桌面复核面板、浏览过滤从标题前缀切到区划码、包格式扩展、
  验收门禁与实施顺序。检查时查实一处缺口：`docs/release-process.md` 承诺「数据模型变更先
  自动备份 db」而代码无实现（全仓 grep `backup` 仅命中私钥提示）——列为实施第 1 步（独立有价值）。
  覆盖率基线一并写入验收标准：现行名称前缀法 24,033/28,952（83.0%）。
- **地域标引 · 第 2 步（写侧建议层）**：`parse.SuggestRegion` 在既有读侧 `InferRegion`
  （行为不变，界面显示仍走它）之上给出可写/不可写判定——名称前缀 R1 省级、R2 地级
  （含「深圳经济特区」等别名，`geo` 已内置）算**高置信**；新增 R3 发布机关名命中
  （新函数 `geo.MatchContained`）只算**中置信**，按拍板只进报告不写库；名称与机关指向
  **互不隶属**的两个行政区算**冲突**（同链如「石家庄市…」+「河北省人大常委会」不算冲突），
  转人工；判不出一律留空。`geo.MatchPrefix` 与 `MatchContained` 共用一份匹配实现，
  口径不会分叉。测试：`geo.TestMatchContained`、`parse.TestSuggestRegion`（冲突/中置信/
  直辖市路径名不重复/依据文案非空）。
- **地域标引 · 第 3 步（库层 runner + CLI）**：新增 `ingest.RegionMarker`（`Scan` 只读分类 /
  `Apply` 只写高置信且 `region_code` 为空、`region_reviewer` 一律留空=机器建议 · 待复核、
  逐笔写 `region_log` 并带 `batch_id` / `Undo` 按批次撤销且**不回滚人工落判过的行**，
  默认也是先干跑计数）与 CLI `openlaw-region`（默认 dry-run 出全量分类 CSV，含已标注行）。
  真实语料 28,952 条试采：高置信 **24,033**（与既有名称前缀基线 24,033 逐条一致，读写同口径）、
  中置信 90、冲突 0、无法判定 4,829；试采后 `region_code` 仍 0 条、`region_log` 仍 0 行（只读为实）。
  如实记录两点：`law.issuer` 仅 5,214/28,952（18%）有值，故 R3 通道能补的量有限；
  「兰州经济技术开发区条例」这类名称省略「市」字的仍判不出（留空，不猜）。
  **尚未 `-apply`**：按设计须人工核对报告后才谈写入。
  测试：`ingest/region_test.go`（扫描不改库、只写高置信、审计 actor/batch_id、
  重复执行写 0 条、撤销先干跑后执行、人工落判不被回滚）。
- **地域标引 · 第 3 步之写入（2026-10-29，人工核对报告后 `-apply`）**：写入前先取快照
  `data/backups/openlaw-v4-preapply-20261029T151600Z.db`（`integrity_check=ok`、v4、28,952 法规、
  `region_code` 0 条）。首次写入 24,033 条后逐表计数与基线完全一致（law 28,952 / document 36,109 /
  law_version 36,109 / article 1,367,161 / import_log 55,930 / validate_log 36,115 / FTS 1,367,161），
  审计 24,033 条全为 `suggest`/`actor=openlaw-region`、`from_code` 全空、署名全空。
  **一致性自检抓出一条误标**：「台湾渔船停泊点边防治安管理办法」（issuer=公安部，
  `effect_level=部门规章`）按名称前缀被判 710000 台湾省——名称里的地名不等于法规的地域归属。
  据此在库层加护栏 `nationalEffectLevels`（宪法/法律/行政法规/监察法规/部门规章/司法解释/欧盟三类
  不按名称标地域；「其他」不在列内，因其既可能国家级也可能地方级），并**整批撤销后按新口径重跑**：
  批次 `region-20261029T151705Z` 撤销 24,033 条 → 新批次 `region-20261029T155448Z` 写入 **24,032** 条。
  最终分类：高置信 24,032（83.0%）| 中置信 90 | 冲突 0 | **国家级不按名称标 2,820** |
  无法判定 2,010。护栏只从「高置信」移走 1 条（即误标那条），其余 2,819 条原属「无法判定」——
  于是「留空 4,920」被如实拆成「本就不该有地域 2,820」与「真的判不出 2,010」。
  另如实记录语料缺陷：`is_local=0` 却有地域的 3,612 条（如「山东省地震群测群防办法」是地方政府规章），
  `is_local` 本身不可靠，只报告、不当护栏用。
  测试：`TestRegionNationalEffectGuard`（部门规章不误标、「其他」不被否决）。
- **地域标引 · 第 4 步（桌面「地域标引」复核面板）**：把已写入的 24,032 条机器建议接上人工闭环。
  库层新增落判层 `ingest/regionreview.go`：`Review`（`confirm` 确认或改选地区 / `reject` 驳回 /
  `clear` 清除标注；复核人与结论依据在库层强制，写 `region_log(action=…, source='manual',
  actor=复核人)`）、`BulkReviewMatch` 干跑 + `BulkReview` 执行（**执行必须带回预览数**，
  预览与执行之间队列有变即中止；单次上限 500 条，首版只做逐条 + 小批）、
  `ReviewStats`（待复核 / 已确认 / 已驳回留空 / 未标注）、`ReviewLog`、`SuggestOne`；
  `Scan` 的分类抽成 `classify`，全量扫描与单条预览共用同一口径。
  **顺带修一条写路径漏洞**：人工驳回后 `region_code` 留空但署名仍在，原 `Apply` 会把机器建议
  重新填回去、把人工结论顶掉——现 `Apply` 的 WHERE 增加 `region_reviewer IS NULL`，
  `Scan` 把这类行分类为 `rejected`（不再当待判定）。
  桌面新增 `desktop/regionreview.go` 六个绑定（`RegionReviewStats` / `RegionReviewList` /
  `RegionReviewDetail` / `JudgeRegion` / `RegionBulkPreview` / `RegionBulkApply`），一律经
  `ingest.RegionMarker`——桌面不是第二条写路径；纳入绑定契约门禁（42 方法 / 51 处调用核对通过）。
  前端专业模式加「地域标引」面板：统计条、队列（机器建议优先）、预览（当前标注 / 机器判定 /
  判定依据 / 复核记录）、确认·改选·驳回·清除、按省批量（先干跑后执行）。状态一律用
  「机器建议 · 待复核」「地域未标注」「已人工复核」，未标注显示「缺失/未知」。
  开发中抓到一处诚实性错误：详情用机器建议码填 `region_code`，会把未标注条目显示成已标注——
  现 `region_code` 一律取库中实际值。测试：`ingest/regionreview_test.go`（署名强制、
  驳回不被机器顶回、改选留痕、批量预览数与上限）、`desktop/regionreview_test.go`
  （队列排序与状态口径、详情不得虚标、按省批量与预览数不符即中止）。
- **地域标引 · 第 5 步之一（浏览过滤切区划码）**：桌面浏览的地域过滤从「仅名称前缀」改为
  **已标注行按 `law.region_code` 前缀 + 未标注行回退名称前缀**（省级取 2 位、天然含下辖地级；
  地级取 4 位）。已标注行**不再回退名称**——码优先，人工落判不被名称推翻；代价如实写进测试
  （标题写「石家庄市…」而人工落判为省级 130000 的条目，按市过滤不再命中）。
  真实语料只读逐省核对（34 个省级单位）：旧口径 24,033 = 新口径 24,033，**净增 0、净失 0**，
  仅按码 24,032；差的 1 条正是护栏故意不写码的「台湾渔船停泊点边防治安管理办法」（部门规章），
  只有名称回退口径查得到它。如实说明：现有码本就由名称前缀口径写出，故切码当下命中集合不变，
  价值在人工改选之后（过滤随复核走）——不得声称切码即提升覆盖。
  显示以库中值为准：`LawRow` 新增 `region_code`/`region_source`，前端按来源区别显示
  「××（机器建议 · 待复核 / 已人工复核 / 随更新包携带 · 待复核）」「地域未标注（名称推定：××）」
  「区划码 …（不在内置区划表）」；`BrowseStats` 的未标注数改按库中码统计（与过滤子句同口径），
  统计条如实说明「这些按标题前缀匹配，其余按区划码匹配」。
  测试：`desktop/region_test.go` 种子扩至 LR1–LR9，断言按码命中、未标注回退、码优先于名称、
  `unknown` 码显示、未标注数按码统计。
- **地域标引 · 第 5 步之二（更新包携带地域）**：`changes.csv` 升 v3 表头，增
  `region_code`/`region_source` 两列；v0/v1/v2 旧包照常读取，缺的列一律留空（留空就是
  「上游未标注」，不得用默认值伪造），陌生表头仍拒绝。导入按 §9.4 只写码：
  `region_source` **一律改写为 `pack`**、`region_reviewer` 一律留空——接收方界面显示
  「随包携带 · 待复核」，不得显示成已人工复核；上游来源只写进 `region_log.reason`，
  `batch_id` 记 `pack:<generated_at>` 便于按包追溯。守卫：已有码或已人工落判的行不被包推翻
  （既不写码也不留审计）。前端队列徽章区分「机器建议 · 待复核」与「随包携带 · 待复核」，
  预览显示标注来源。顺带更正 `release-process.md` 里「待补：changes.csv」的过期说法。
  测试：`ingest.TestImportRegionCarried`、`pack.TestImportPackRegion`、
  `pack.TestReadChangesLegacyHeaders`。
- **地域标引 · 第 5 步之三（§6 一致性自检报告）**：新增库层只读 `ingest.RegionMarker.Audit()`
  与 CLI `openlaw-region -check [-check-report <csv>] [-json]`——逐项计数 + 逐条 CSV，
  **只报告、不自动改**：矛盾项一律交人工在桌面「地域标引」面板落判。真实语料实测（只读，
  跑完 `region_log` 仍 72,098 条、库文件未变）：28,952 部中矛盾项 4,590 条——地方类法规未标地域
  979（地方性法规 877 + 地方政府规章 102）、国家级效力却标地域 0（R0 护栏有效）、
  效力等级未标注却标地域 2（两条「台湾省出席全国人大代表协商选举方案」，效力等级为空）、
  `is_local=1` 未标地域 877、效力等级属地方级但 `is_local` 未标记 3,711、
  已标地域但无地方效力依据 2。口径按实测修正并如实记录：设计稿原写的「`is_local=0` 却有地域」
  命中 3,611 条，其中 3,609 条是地方政府规章——它们本就是地方级，只是 `is_local` 从未置位，
  照原口径报会把 `is_local` 自己的毛病算成地域的毛病，故拆成两条。`is_local` 只作线索、不改数。
  测试：`ingest/regionaudit_test.go`（逐项计数、地方政府规章不得虚报、自检前后指纹一致 = 只读）。
  至此设计 §8 的第 5 步三块（浏览过滤切码 / `pack` 列扩展 / 一致性自检）全部完成。
- **地域标引 · 复核动作对齐 CLI**：`openlaw-region` 新增 `-stats`（复核面统计，与桌面面板同口径）、
  `-review <条目编号[,编号…]> -verdict confirm|reject|clear [-code <区划码>] -reviewer <复核人>
  -reason <结论依据>`（逐条落判）、`-bulk [-province <码前缀>]`（批量落判：缺省只计数，
  执行必须 `-apply -expected <上一步计数>`，计数变了即中止）。全部走 `ingest.RegionMarker`
  同一入口——桌面与 CLI 都不是第二条写路径；批量只挑「机器建议 · 待复核」，人工已落判的行绝不被推翻。
  顺带修正读侧口径：`region_reviewer` 空串与 NULL 同义，没有署名的行不得算「已人工复核」
  （新增 `ingest.SQLReviewerSet`/`SQLReviewerBlank`，统计、复核队列、批量范围统一使用）。
  真实语料实测空署名行 0 条：这条是防御性口径修正，现有数据计数不变，不谎称修掉了脏数据。
  真实语料只读实测：待复核 24,032 / 已人工确认 0 / 已复核留空 0 / 未标注且未复核 4,920；
  按 `13`（河北省）前缀计数 870 条待流转（未写入，跑完 `region_log` 仍 72,098 条）。
  测试：`cmd/openlaw-region/review_test.go`（未计数即拒绝执行、计数不符即中止、人工落判行不被
  批量推翻、缺复核人即拒绝、驳回落空但已复核并留复核记录）+
  `ingest.TestRegionReviewBlankReviewerIsNotReviewed` + `desktop.TestRegionReviewBlankReviewerNotReviewed`。
- **修复（直辖市路径重复）**：`geo.PathName` 对省市同名的直辖市会拼成「北京市 · 北京市」
  （实测界面上就这么显示）。连续同名只保留一次，现为「北京市」；`geo_test.go` 覆盖
  110000/110100/120100/310100/500100。
- **诚实措辞修正（定位）**：坐标来自系统定位服务（macOS 可能经由其 Wi-Fi 定位数据库），
  因此 plist 用途声明、界面提示与 README 一律不再声称「不联网」，改为如实说明坐标来源、
  不上传、不做 IP 定位、判定在本机离线完成；`TestMacOSBundleContract` 现禁止「不联网」措辞。

- **修复（库总览面板空白）+ 前端绑定契约门禁**：前端 `app().RecentReports(5)` 与
  Go 侧 `RecentReports()` 实参个数不符，Wails 运行期拒绝该调用
  （`received 1 arguments to method 'main.App.RecentReports', expected 0`），
  而面板加载是一整段 try/catch——结果整块「库总览」落入 catch，只剩「读取失败」
  一行，覆盖表/采集记录/复核记录全部空白。`RecentReports(limit)` 现按面板展示条数
  取跨来源最近 limit 份（limit ≤0 取默认 5，>50 钳制）；新增 `desktop/binding_test.go`
  契约门禁：扫描 app.js 中全部 `app().Method(...)` 调用，逐一核对实参个数与
  `main.App` 导出方法一致（调用不存在的方法同样报错），把这类编译期无感的前端
  漂移变成测试期失败。测试：limit 语义（跨来源按修改时间取最近）、默认值与钳制、
  无 incoming 目录如实返回空、门禁当前覆盖 31 个方法 / 40 处调用。
  同一文件再加 **DOM 元素契约门禁**：app.js 引用的每个 `$("#id")` 必须在
  index.html（或 app.js 自己插入的模板）中声明——缺失元素与参数漂移是同一类故障
  （`$()` 返回 null → 整段面板落入 catch 而空白）；已用临时探针确认该门禁真的会
  失败，不是摆设。当前覆盖 91 个元素 id。

- **AGENTS.md（仓库内 AI 代理与协作者约束）**：根目录新增条文，把既有纪律提炼为
  可执行约束——诚实展示（缺失/中断如实标注，禁假数据）、CLI 与桌面端共用同一库层
  runner、写路径从严并验证旧数据真实链路、复核强制署名 + 批量先干跑、默认离线与
  限速护栏不可绕过、签名私钥仓库外 + 导入默认来源信任、提交前验证门禁清单、
  用户可见文案法言法语。

- **来源信任门禁（借鉴 edgeever 内置公钥模型）**：更新包导入
  默认要求签名公钥命中内置受信发布者名单（`pack/trust.go`：名单 + key ID
  轮换 + `VerifyTrusted`/`TrustOf`）；完整性通过但来源未受信 = 拒绝导入且
  零写入；`ImportAllowUntrusted` 与 CLI `-allow-untrusted` 仅供本地自验；
  `openlaw-pack keygen` 生成密钥对并打印待内置公钥；verify/桌面校验输出
  来源信任结论。测试：未受信拒绝且零写入、登记后成功、本地通道、名单守门。

- **语料台 UI 改版（OL-10 UI 阶段，产品名「开源法律法规数据库」）**：渐进披露
  双模式——公众模式（默认）：大搜索框首页 + 覆盖卡片 + 卡片流结果 + 类别→法规→
  条款层级浏览（修订沿革时间线）；专业模式：库总览（三层信息架构）/法规检索
  （等级过滤、仅已复核、复制引用格式、引用核对）/人工复核/数据采集与更新
  （渠道状态卡 + 任务区 + 采集表单 + 折叠高级设置）。信任层贯穿：每条结果与
  预览恒显效力等级、复核状态、现行有效/已失效、官方原文链接，pending 条目
  醒目警示；全部术语法言法语化（复核人/结论依据/来源提示/试采等）。
  Go 读侧新增 BrowseLaws/BrowseArticles/LawVersions + Preview/检索补全法规
  要素与时效 + StatusView.last_fetch。关于区块与免责说明内置。测试：浏览/
  沿革/信任字段。

- **语料台 M3（OL-10 运维面板 + 设置面板，六面板全部转正）**：全库体检
  （validate.VerifyManifest + CheckAllArticles，openlaw-check 同路径只读，
  断链明细前 100 条如实标注）；manifest 六要素 + 签名状态（缺失如实报告并给
  CLI 指引）；离线更新包 build/verify/import（pack.* 同路径，build/import
  经单槽任务队列，私钥只经路径引用，import 失败保留旧数据、新条目全 pending）;
  设置面板（语料/schema/通道状态只读 + 风险缓存重载）。测试：体检如实、
  pack 守门、缓存重载。OL-10 M1–M3 主体完成。

- **语料台 M2（OL-10 采集任务面板）**：新增**任务管理器**（单槽互斥、context
  取消贯穿限速点、状态机 + 历史环形 20 条、Wails 事件推进度）。采集面板：
  BrowserOS 通道状态、清单发现（incoming/*/list*.json）、govcn 详情导入任务
  （通道/限速≥2s/上限/dry-run/local）、govlist 清单浏览任务（分类/页数/
  起始页续接/间隔≥2000ms）。共享 runner 提取到库层——`ingest.RunGovcnBatch`
  与 `browser.RunGovListAgent`（中断保留已采 + partial 报告），两个采集 CLI
  改为薄壳调用同一 runner（桌面端不是第二写路径）；`RunGovListBrowse`
  增加每页进度回调。测试：互斥/取消/失败详情/环形历史 + 面板离线守门。

- **语料台 M1（OL-10 全功能控制面板第一期）**：六面板导航（状态/检索/确认 可用，
  采集/运维/设置 置灰待建）。状态面板新增**报告分诊**（读 incoming/ 既有
  report_*.csv/batch_report.csv/govlist_report_*.json：ok/failed/skip 计数 +
  失败原因 top5 直方图，缺列如实标注）与**审计流水**；新增**条文检索面板**
  （FTS5 原样透出 + 法规名/等级补全 + 留证预览 + validate 引用核验五态如实）;
  确认面板增强（风险标记列 TTL 缓存、统计条、批量 dry-run→执行，署名+依据
  库层强制）。前端拆 api.js/app.js。测试：报告分诊（合成 CSV/JSON/坏格式容错）+
  面板方法（临时语料：检索 join/风险标记/统计/批量 dry-run/落判审计/引用核验）。

- **边界纪律进代码（OL-7/OL-8）**：新增 `sdk.OpenReadOnly`（消费方唯一合法入口：
  `_pragma=query_only(1)`、不跑迁移、不写 meta；不用 `mode=ro`——WAL 只读仍需
  -shm/-wal 可写）。版本协商：`Open`/`OpenReadOnly` 先只读 `meta.schema_version`，
  高于 `SchemaMax` 一律拒开且**绝不回写降级**（隐患 H2 根除）；只读入口另设
  `SchemaMin` 下限（消费方不代跑迁移，指引升级语料）。导出 `SchemaMin/SchemaMax`；
  `manifest.json` 新增 `producer_version`/`schema_version`（Ed25519 签名覆盖，旧包
  缺字段按来源未知处理）。错误文案给出两条出路。测试：v99 拒开且标记不动、
  只读不迁移（v2 语料只读报错、写入路径正常升级）、query_only 挡 INSERT、空库拒开。
- **桌面客户端首版（OL-10）：`desktop/`「OpenLaw 语料台」**（Wails v2.17.0 对齐
  OpenCourt；仅此壳需 CGO，核心库仍纯 Go；内置 `-framework UniformTypeIdentifiers`
  补齐 wails v2.17 darwin 生产构建链接缺口，构建标签 `desktop,production` 已写入
  源码注释）。面板：语料状态（计数/效力分布/schema/producer_version/许可）+
  人工确认闸口 UI（pending 队列/过滤、留证正文与 review_log 对照、确认/驳回/重置
  必须署名+依据，落判复用 `ingest.Confirmer.Apply` 同一审计路径，不新增写路径）。
  5250 条 pending 的确认瓶颈从 CSV 流转升级为界面流转。

- **浏览器能力内聚（OL-9）：清单采集通道落位本仓库**。新增 `browser` 包：自实现
  最小 MCP Streamable HTTP 客户端（initialize/tools/list/tools/call，SSE 帧与
  会话头处理；**端点回环硬校验**——非 127.0.0.1/localhost/::1 直接拒绝）+
  BrowserOS neo 客户端（懒握手、最小工具面校验 tabs/read/grep/evaluate、
  UNTRUSTED_PAGE_CONTENT 防注入包裹剥离、默认离线：端点未配置调用即报错给指引，
  绝不降级其他抓取）。新增 `cmd/openlaw-govlist`：国家规章库清单人在环代理浏览
  （官方列表页唯一起点、跳转控件等价人工跳页并核验选中页码、≥2s 限速、≤200 页/
  会话、URL 硬校验 http(s)+.gov.cn 族+.htm(l)/.shtml、cat 按发布机关推断、
  产物 list_agent_<ts>.json + sha256 报告落盘）。护栏与 OpenCourt
  neutral/govlistassist.go 同源（真机 1000 页验证过的形态），按「谁拥有语料谁
  拥有采集」边界落位——本仓库独立分发不再依赖 OpenCourt 完成清单层。
  测试：fake 浏览器跳转驱动多页/去重/分类过滤/起始页续接/end_of_list/限速下限
  （虚拟时钟）/伪装域过滤 + MCP 回环拒绝 + httptest 握手全链路。

- **地方政府子域抓取通道（-local）**：`openlaw-govcn -source gzk -local` 放行
  混合清单 2629 条地方政府规章直链（*.gov.cn 子域）抓取。主机策略后缀族匹配
  （防伪装域 gov.cn.evil.example）、重定向逐跳复查、**每站 robots 独立强制
  fail-closed**（真机已有站点 Disallow: / 被正确拒抓）、限速/UA/import_log/
  留证纪律与主站通道全同；doc_id=`govlocal_<url_hash>`、留证独立
  `incoming/govlocal/`、source_type 标注地方政府官网；正文容器真机扩展
  zfxxgk_content（政务公开模板）/wz_content/gzkwz_con（规章库模板；RE2 无
  负向前瞻——首轮 MustCompile panic 教训，精确 class 备选防误配外层
  container）；清单层 `LoadGovcnList(path, allowLocal)` 默认关闭（地方直链
  维持 skip_bad_url 如实交回，显式 -local 才抓——产品决策显式化）；测试：
  hostAllowed 表驱动（含伪装域拒绝）+ 清单双模式 + httptest govlocal 端到端。
  真机三轮终态（2629 条地方直链）：**1305 条入库 pending**（留证
  `incoming/govlocal/`）；解析失败 745（JS 渲染骨架/长尾模板转人工）；
  robots 拒绝 374（DNS 失效、412/413 反爬、Disallow: /——fail-closed，
  重试证实确定性拒绝）；单页多规章冲突 87、HTTP 错误 85、其他 70、
  skip_no_date 46；容器两轮扩展使入库 554→1305（留证复用离线重解析，
  不重复联网）。
- **gzk 清单全量真机采集落地 + skip_bad_url 导入语义**：OpenCourt 跳转驱动批量采集（`cmd/govlistcollect` + 缺口补采）覆盖官方清单全部 1000 页（真机探测证实第 1000 页为末页、每页 7 条），http 过滤 bug 修复后 5 分片合并去重共 **6667 条**（部门规章 1594 / 地方政府规章 5073；www.gov.cn 4026 条走本通道，2641 条地方政府直链转人工）；`LoadGovcnList` 不再对不合规 URL 整单拒绝——如实交回并在导入报告记 `skip_bad_url`（保留原 URL 供人工处置，不静默丢弃、不越主机策略抓取）；主站 `http://` 详情页 URL 归一化 `https://`（去重前，两形态并一条；真机证实官方清单 docurl 大量 http 形态，301→https）；新增 `scripts/govmerge.py`（分片合并去重 + 区段覆盖分析）；dry-run 小样本验证：主站条目解析正常、地方政府直链全部正确记 skip_bad_url。
  真实导入完成（2026-10-27）：主站 4026 条 → **3945 条入库**（部门规章 1522 +
  地方政府规章 2423，均 pending 待人工确认）；超时失败经幂等重试全部恢复；
  终态 failed 72 = 60 真版本冲突（同一规章官网双 URL，canonical 版本已入库，
  裁定为重复无需补录）+ 11 单页多规章（官网一页合并发布多部规章、各有"第一条"
  → UNIQUE 冲突如实回滚转人工）+ 1 正文形态异常（29 字页面转人工核查）；
  另 skip_no_date 11 条留证转人工

- **人在环代理浏览模式真机校准**：规章库默认列表为混合清单（无分类页签）——cat 按发布机关逐条推断（与本仓库 `gvgzResolveLevel` 同规则）；翻页为官方分页按钮 DOM 点击；清单 URL 校验放宽至 `.gov.cn` 域名族并如实记录地方政府规章直链（本通道主机锁 www.gov.cn，此类条目报告记 skip_bad_url 转人工，独立通道与否另行评估）；文档边界已同步（docs/sources-govcn.md）

- **清单层新增「人在环代理浏览」模式（gov.cn 两库通用）**：OpenCourt 内置智能体经 BrowserOS neo 驱动用户真实浏览器在官方列表页翻页浏览收集清单（起点 URL 白名单、官方 UI「下一页」两段式点击、限速 ≥2s/页、单会话 ≤200 页、URL 硬校验、审计），产物 list.json 与本仓库清单契约完全一致——合规定位与「人工浏览+导出」等价（主站 robots 允许 /zhengce/）；仍绝不程序化访问 sousuo/sousuoht 检索域、绝不逆向 Athena 鉴权；flk 等硬禁止站不适用（其 robots 禁止一切自动化）。OpenLaw 侧零代码改动，文档边界已更新（README 来源合规边界、docs/sources-govcn.md）

- **国家行政法规库来源（gov.cn xzfgk，新源）**：两段式合规接入——清单由浏览器脚本 `tools/govcn-xzfgk-export.user.js` 人工导出（sousuo 检索域 robots `Disallow: /`，不得程序发现），`openlaw-govcn` CLI 按清单抓详情页（主站 robots 允许；主机锁 www.gov.cn、限速 ≥2s、UA 如实、import_log、原始 HTML 留证 incoming/govcn/）；TRS 正文容器解析（div 深度配对）→ Markdown → 落款日期保守推断（InferDates 优先、清单 pubtime 兜底、无则转人工）→ effect_level=行政法规、pending 人工闸口、AutoExpirePrior 版本链、无条文结构走全文即一节打标（修改/废止决定防误拆 WholeTextForce）；doc_id=govcn_<content_id> 幂等续跑。合规画像与用法见 docs/sources-govcn.md
- **国家规章库来源（gov.cn gjgzk，同一通道扩展）**：`openlaw-govcn -source gzk` + 浏览器脚本 `tools/govgz-export.user.js`（规章库 SPA 结果 DOM 导出：标题/详情 URL/分类页签 cat/发布机关 puborg；其 Athena 检索接口带 RSA appKey 鉴权——绝不逆向）。effect_level=部门规章/地方政府规章（清单分类直取，缺分类按发布机关保守归类，皆缺 skip_no_meta 转人工）、issuer=清单发布机关；详情页 URL 放宽至任意 gov.cn 路径（公报页可挂），留证分离 incoming/govgz/；清单标题优先于公报页脏 <title>。实网验证：《网络反不正当竞争暂行规定》（市场监管总局令第91号）公报页抓取入库，落款推断 pub=2024-05-06/eff=2024-09-01、43 条正确切分

- **语料 manifest 许可声明（v2 字段）**：`manifest.json` 新增机器可读 `license`/`attribution`（DATA-LICENSE.md 的签名内形态，默认措辞与 pack 更新包统一为 `validate.DefaultLicense/DefaultAttribution` 单一出处）；`openlaw-check -build-manifest` 支持 `-license/-attribution` 覆盖。字段受 Ed25519 签名覆盖——重新打包换许可即验签失败。EU 语料重使用署名义务（© European Union）自此随 core 包分发闭环；OpenCourt 状态面板透出「数据许可」

- **部署面（make build / build-all + docs/deploy.md）**：OpenLaw 部署形态明确为「CLI 单文件 + 可迁移数据目录 + 进程内 SDK」（无常驻服务/端口）。Makefile 新增 `build`（当前平台 dist/ 11 个 CLI）与 `build-all`（darwin/linux/windows 交叉编译——纯 Go modernc sqlite，CGO_ENABLED=0 即开即用）。docs/deploy.md：三种使用形态（独立 CLI / OpenCourt 内嵌——最终用户不需要 OpenLaw 二进制 / 库模式）、数据目录整体迁移、装后验证、签名私钥与 manifest 首次部署流程（未生成 manifest 时 UNVERIFIED 是闸口正常表现）、日常运维与备份、签名更新包分发、与 OpenCourt 配置对接

- **SDK 检索面（Search + GetArticle，OpenCourt M4 对接）**：`Search` 暴露 search/ FTS5+LIKE 能力并补版本上下文——每条命中携带 law_name/version 区间/expire_date/confirm_status/lang/snippet（上层据此映射生效状态：expire 非空→AMENDED，绝不自动判 REPEALED）；中文多词空格分词走多词 AND（unicode61 不切 CJK，FTS 短语必失败的实网修复）；零命中 ok+warning 不是错误；pending 命中附 12.3 提示。`GetArticle` 按 article_id 取全文详情 + trace；断链 OL-1006 数据照常完整返回供人工核对。docs/api.md 同步。OpenCourt 侧 `plugins/law_openlaw.go` 实现 LawSourcePlugin（进程内 sdk，禁直连 DB；go.mod replace 本地联调；config openlaw.data_dir + OPENCOURT_OPENLAW_DATA_DIR；未配置 nil 降级；断链命中透传 UNVERIFIED），真实语料端到端验证通过

- **RL-2 配额探测（openlaw-eu-text -probe + Cellar.Probe）**：EU 站点按客户端指纹分桶限流，curl 探到 200 不代表 Go 桶可用——探测必须同指纹链。`Probe` 走与正式抓取完全相同的 policy/Transport/UA/robots 缓存：robots.txt + 一次 expression RDF GET（robots 拒绝则不发起，合规省配额），结构化判定窗口开/限流/输入错误，结论写 import_log `[cellar-probe]`；退出码 0=窗口开 / 3=限流中 / 2=其他，任务编排可直接判。附带 `HTTPStatusErr` typed 错误（getCellar 非 200 携带状态码——RL-3 退避判据）与 robots 缓存 `LastStatus` 状态暴露

- **EU M1 代码 review 修复**：①`openlaw-eu-text` dry-run 不再多发 FetchWork 元数据请求（省 Cellar 配额，RL 纪律）；②`SplitArticlesEU` 补条号递增过滤（与中文通道交叉引用误拆同型防御；前向引用局限显式钉测试）；③`Cellar.policy()` 惰性缓存——TLS Transport 全生命周期复用（原每请求新建，连接池不复用）；④`FetchText` item 下载失败原因收集入最终错误；⑤文档 parser_version 统一为实际值 `openlaw-parse/0.1.0+formex-eu`（原 formex-eu-v1 系设计稿旧命名）

- **TLS 指纹兼容修复**：Go 1.24+ 默认 ClientHello 带 X25519MLKEM768 后量子 key share，JA3 指纹异常被 EU 出版局前置 Azure Front Door WAF 按机器人持续 429（连 robots.txt 都取不到，curl 同 IP 却 200）；`FetchPolicy.Transport` + Cellar 默认限定 TLS 曲线偏好（X25519/P-256）修复——UA 仍如实标识，不冒充浏览器
- **EU 全文通道 M1（openlaw-eu-text + Cellar.FetchText + parse.ParseFormexACT）**：推翻「EU 全文只能人工」旧结论——Cellar representation 层四步链（expression→manifestation→item）全程无 WAF 可程序化下载全文；FORMEX ACT XML 条文边界来自 `<ARTICLE IDENTIFIER>` 结构元素（GDPR 实测 99 条），零正则零猜测；`Importer` 支持预置 Articles+Lang+ParserVersion（document.lang/law_version.lang 落库，parser_version=openlaw-parse/0.1.0+formex-eu 可追溯），`SplitArticlesEU`（英文 Article N）供 XHTML 回退与 pack 回灌，pack changes.csv +lang 列（v0/v1/v2 表头向后兼容）+xml 原始层；confirm 仍 pending 人工闸口。实网发现：expression URI 语言后缀大写（.ENG）；publications.europa.eu→op.europa.eu 域名迁移（重定向白名单锁双域）；op.europa.eu 429 限流极严（fail-closed 长退避）。限流/配额后续工作独立为任务清单 docs/tasks-eu-rate-limit.md（RL-1 pilot 重试 / RL-2 配额探测 / RL-3 抓取退避 / RL-4 批量配额规划 / RL-5 限流报表 / RL-6 指纹巡检）
- **效力等级补标（parse.InferEffectLevel + openlaw-level）**：flk 存量 effect_level 全空（zip 名无分类）——高置信名称规则（两高→司法解释、国务院开头→行政法规、全国人大/常委会开头→法律、34 省级全称开头/自治州县旗/经济特区/`^1-7字市`开头→地方性法规、「中华人民共和国X法」精确结尾→法律、宪法开头→宪法），无法判定一律留空绝不猜；默认 dry-run 出报告，`-apply` 写库 + `law.remark` 留痕规则号 + 按名称置 is_local，人工 confirm 可纠正。实跑 22,616/23,739（95.3%）补标，留空 1,123 转人工。附带：**schema v3**（effect_level CHECK 增「宪法」，v2 库自动 12 步重建升级）；存量 `law.name` 文件名产物尾巴清理（3,854 条）+ batch 通道源头 TrimRight
- **人工确认流程（openlaw-confirm + review_log 审计）**：pending 语料的抽样→复核→落判→审计闭环。`stats`（进度与风险面，风险标记取自 provenance 持久事实：日期推断/全文即一节/缺公布日）、`sample`（复核清单 CSV：高风险优先+效力等级轮转，附 sha256/原文路径/正文首尾摘要供与官方页比对，可直接填 verdict/reviewer/note 回填）、`apply`（清单落判：署名必填、未填行跳过、单行失败不中断、幂等）、`bulk`（条件批量：默认 dry-run，执行必须 -yes+署名+依据，起始状态按裁决限定——confirm/reject 从 pending、reset 从 confirmed/rejected）。一切流转写 review_log（谁/何时/依据什么）并同步 provenance JSON confirm_status；绝不允许无审计痕迹的确认。实跑风险面：日期推断 5,162、全文即一节 1,451 强制进队列最前。附带性能修复：`article(doc_id)`/`document(confirm_status)` 索引（SQLite 不为外键自动建索引，复核清单相关子查询曾全扫 118 万行）
- **全文即一节通道（whole-text ingest）**：无「第X条」结构的文档（决定/决议/公告/名单类）以单条 article 承载全文——`article_no="全文"`（约定值）、`parser_version` 带 `+whole` 后缀、import_log 留痕；可全文检索但语义为整份文档而非条文，条文级功能（引用校验/要件分析）按后缀整体排除（docs/data-dictionary.md 已定义）。`ingest.Request.WholeTextMode`（单文件导入保持严格默认关闭）；pack changes.csv 增 `whole` 列（旧格式向后兼容）；batch 报告状态 `ok_whole`/`ok_whole_inferred`。实跑：1,451 个决定/决议类入库，批量通道 fail 清零（仅剩 2 个同名同日不同文本真冲突转人工）
- **日期推断通道（parse.InferDates + batch 兜底）**：文件名无日期段的存量（flk `名称_.docx`）从正文落款保守推断——生效日=日期后紧跟「(起)施行/生效/执行」、公布日=窗口内「通过/批准/公布/发布/签署/修订/修正」，均取文末命中；无命中仍转人工绝不猜。推断写溯源 `effective_date_inferred=true`（批量通道日期一律 inferred，含文件名日期），报告状态 `ok_inferred`。实跑：4,560 个无日期存量 → 3,711 推断入库，82 仍转人工
- **pack docx 层闭环测试**：manifest 收录/包内复制/verify/导入空目录按 docx 提取入库全链路单测
- **docx 导入路线（parse/docx + importer 泛化 + cmd/openlaw-batch）**：flk 存量主格式为 .docx——`parse.ExtractDocxText`（zip 容器 `word/document.xml` 提取，实体解码）；importer 按扩展名分流（docx/pdf/txt 自动提取，.doc 遗留格式报错转 `textutil -convert docx`），原始层按真实格式落位 `<kind>/<doc_id>.<ext>`（manifest/pack 同步支持 docx/txt 层）；**条号递增序列过滤**修复交叉引用误拆（「违反本规定第七条」不再成为条文起点——实网 UNIQUE 冲突根因）；**孤儿层恢复**（失败运行回滚遗留的落盘文件，库内无行时允许覆盖重跑并留痕）；**版本链自动接续**（AutoExpirePrior：同法开放旧版自动闭合到新版生效日、回填历史版本自动设 expire；同生效日真冲突仍拒绝——批量专用，单文件导入保持严格）。`openlaw-batch -report <scan_report.csv>` 三层去重（报告内 sha 重复/库内同 sha/doc_id 冲突），逐条失败不中断，产出 batch_report.csv。全量实跑：31,615 存量 + 5,927 个 .doc 经 `textutil` 离线转换产物 → **25,697 文档 / 1,042,266 条文入库**（版本链闭合 7,063 个历史版本；转人工=1,291 无条文标记的决定/决议类 + 3,936 文件名无日期 + 73 docx 无文本）。**区间前移重链**（AutoExpirePrior）：既有闭合区间跨过待导入生效日（中间版分批到达，如 .doc 与 .docx 分两批）→ 旧版 expire 自动前移到新版生效日并留痕 import_log，消解 536 个分批到达版本冲突；同生效日真冲突仍拒绝
- **存量盘点（cmd/openlaw-scan）**：批量下载 zip 盘点与分类——GBK 文件名解码（flk 等中文站点 zip 条目名非 UTF-8）、可选解压（防路径穿越、防覆盖）、逐文件 SHA-256（导入时复用判篡改）+ 重复检测、文本可用性探测（docx 取 `word/document.xml` 的 `<w:t>` 正文；pdf 走文本层提取；扫描/空/未识别分类计数）；产出 CSV 报告（zip,entry,out,ext,size,sha256,text,dup_of）供人工审阅与后续批量导入。盘点层与导入层分离：不写 SQLite。支持顶层散文件盘点（转换产物目录等，zip 列=`(散文件)`，out 即原路径）。实网存量实测：317 个 flk 批量下载 zip（848MB，.docx 为主）
- **欧盟法律元数据接入（ingest/cellar + cmd/openlaw-eu）**：欧盟出版局 Cellar SPARQL（官方开放程序化入口，robots `Allow: /`，与 flk 的「禁止自动化」性质相反）——CELEX → work named graph → ELI/CELEX/类型/生效日+适用日（欧盟特有双日期）/官方公报出处/**显式废止与依据关系**；`openlaw-eu -celex 32016R0679` 一条命令完成 law 主表 upsert + 关系挂载（仅挂已入库目标法，一律 pending 人工确认；目标未入库计数跳过、可重跑补齐）；原始三元组 JSON 落 `data/incoming/eu_<celex>_work.json` 留证，每次 SPARQL 访问进 import_log（默认 2s 礼貌限速；fail-closed）。数据模型 v2：`law +eli/celex`、`effect_level +欧盟条例/指令/决定`、`law_version +application_date/lang`、`document +lang`、`relation_type +依据`——v1 库自动原地迁移（重建表保数据）。全文文本不在本通道：EUR-Lex 网页有 CloudFront WAF 挑战（等同 flk 只能人工保存），已实网核实（docs/sources-eu.md）
- **更新包共享合规（pack）**：manifest 新增 `license/attribution` 字段（随 Ed25519 签名保护，verify 无需改动）——欧盟等来源要求重使用署名；`openlaw-pack build -license/-attribution` 可覆写，默认「公有领域+署名出处」声明
- **跨源一致性核验（compare/ + cmd/openlaw-compare）**：同一法律在不同官方来源的双重复核——字节级（SHA-256，仅作记录）+ 文本级（去全部空白、Kangxi 部首 214 码位折叠、TRS 正文容器 `UCAP-CONTENT` 提取）；判定 bytes_identical / identical / contained（单行法 ⊂ 整期）/ covered（句段全覆盖，容忍分页页眉页码插入噪声）/ different（给出首个差异位点、上下文与未命中句段样例）。退出码 0=一致 / 1=实质差异 / 2=错误
- **重要发现（实网核验）**：国务院公报**整期 PDF 为扫描图像版**（无文本层，触发 OL-1009 拒绝）——公报正文入库应走**单文档 HTML 页**（`gongbao/<年>/issue_<id>/<月>/content_<id>.html`，正文在 UCAP-CONTENT 容器）；整期 PDF 仅作原始出处存档，如需其文本须走 OCR。另据用户确认：**flk 的单行 PDF 亦有一部分为扫描版**——文本核验替代路径：flk 在线浏览页手动复制全文存 `.txt`（浏览器手动操作，合规）、或改用两侧 HTML 文字源；两侧皆扫描时只能转 OCR（暂未实现）。`openlaw-compare` 遇无文本层 PDF 会报错并输出上述替代路径指引
- **更新包（pack/ + cmd/openlaw-pack）**：FR-06 闭环——build（复制 pdf/md/provenance + changes.csv + manifest + Ed25519 签名）、verify（签名/逐文件哈希/拒绝未收录文件）、import（先校验后导入，失败拒绝整包保留旧数据；条目 confirm_status=pending 转人工）
- **PDF 文本层提取（parse/pdftext）**：基于 ledongthuc/pdf（纯 Go，与 OpenCourt 同款依赖）——`openlaw-ingest` 的 `-md` 转为可选，留空自动提取文本层→去碎片化→条文锚点重插→拆分入库；无文本层（扫描件）明确拒绝并提示转 OCR（OL-1009），绝不静默入库；部首码位映射（⼆≠二）等保真问题由 confirm_status=pending 人工确认兜底
- **批量抓取（ingest/harvest + robots + openlaw-fetch -list/-batch）**：robots.txt 强制执行（404/403=无限制、5xx/网络错误=fail-closed 拒绝、最长前缀匹配、同长度 Allow 优先）；`flk.npc.gov.cn` 因 robots 明确禁止任何自动化采集列入**硬禁止名单**；国务院公报 `www.gov.cn/gongbao/` 为可批量源——两阶段：目录页→candidates.csv（人工审阅）→限速下载（默认 2s/条，单条失败不中断，全部写 import_log）。实网验证：当期公报整期 PDF（约 30MB）成功入暂存区
- **抓取（ingest/downloader + cmd/openlaw-fetch）**：显式触发的 PDF 抓取——默认离线不自动联网；HTTPS-only + 来源域名白名单 + 重定向逐跳复核 + 大小上限 + Content-Type 必须为 PDF；只进 `data/incoming/` 暂存区，`source_url/http_status/content_type/抓取时间/SHA-256` 全部写 import_log；提供 `-md` 时继续走同一导入闭环（confirm_status 默认 pending 转人工）
- **存储层（store/）**：SQLite 全量 DDL（law / document / law_version / article / element / case_fact / relation / conflict / import_log / validate_log）+ FTS5 虚拟表与触发器 + 版本时效区间重叠检查（左闭右开）
- **导入链路（ingest/ + cmd/openlaw-ingest）**：PDF → SHA-256/MD5 → 溯源 JSON（必填字段齐全）→ 条文拆分 → 事务入库 → import_log；任一环节失败整批回滚并记 rolled_back
- **校验链路（validate/）**：六环节断链检测（版本→文档→文件→哈希→manifest→签名），失败写 validate_log 并返回 OL-1006/OL-1007/OL-1008，不抛异常；manifest 生成与 Ed25519 签名/验签；引用校验（时间点回溯版本 + 条款号 + 文本相似度）
- **SDK（sdk/）**：Result/Trace 结构体 + Status 五态（ok/expired/broken_chain/not_found/need_manual）+ OL-1001~OL-1009 错误码；ResolveVersion / CheckCitation / AnalyzeElements / FindRelation / DetectBreak / Desensitize
- **脱敏（element/desensitize）**：姓名（自定义名单 + 角色上下文）、身份证号、案号、企业名称四类替换，返回本地还原映射
- **运维（cmd/openlaw-check）**：每日哈希重算 + manifest 签名校验 + 断链清单
- **测试**：条文拆分、日期边界（生效当天命中/失效当天不命中）、导入失败回滚、断链六环节、哈希篡改 OL-1007、manifest 篡改 OL-1008、脱敏覆盖率、端到端验收（导入 → 引用校验命中 → 篡改 PDF → 断链）

### 已知限制
- 扫描件 OCR 未实现（仅接口就位，无文本层 PDF 会被拒绝导入并提示 OL-1009）；文本层文本提取存在部首码位映射等保真风险，依赖人工确认兜底
- 欧盟通道目前仅元数据+关系（law 主表级）；全文须人工保存 EUR-Lex（WAF 挑战）后走 openlaw-ingest；Cellar 表示层（HTML/PDF 全文直取）语法待按官方文档实现；op.europa.eu 对 robots.txt 有较严限流（429 时 fail-closed 拒绝整个运行，稍后重试即可）
- flk.npc.gov.cn 明确禁止自动化采集（硬禁止），其文本只能人工下载入暂存区；公报批量层只覆盖 PDF 直链（公报文号页为 HTML 全文，未做 HTML→正文通道）
- 中文 FTS5 检索为 unicode61 分词 + LIKE 兜底，术语辅助列与向量混合检索、重排序为后续版本
