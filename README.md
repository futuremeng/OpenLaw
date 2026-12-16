# OpenLaw
<!-- repo-class:start -->
> Repo class: B (public snapshot, read-only for outsiders). Measured 2026-11-29: public face is 30 commit(s) behind HEAD (last commit 2026-11-23) | internal face is 2 commit(s) behind HEAD (last commit 2026-11-29). Nothing published shows current behaviour until the next push; do not judge behaviour from any published HEAD.
> Policy: jiulu-knowledge / Strategy / repo-split-convention.md | Public: https://github.com/futuremeng/OpenLaw | Internal: https://gitea.jiulu.ltd/iop/OpenLaw
<!-- repo-class:end -->

本地化的**可溯源法律知识底座**。向上层应用（出版审校、文本纠错、智能庭审模拟、案件推演、证据缺口分析等）提供版本解析、条文校验、要件比对与溯源能力，**不承担最终法律判断**。

> ⚖️ 输出为辅助参考，不构成法律意见。详见 [DISCLAIMER.md](DISCLAIMER.md)。

## 核心原则

- **可溯源**：任一输出结论必须能反查到原始 PDF；溯源链任一环节失败显式返回断链（OL-1006），绝不静默通过
- **默认离线**：不联网、不上传案件材料；数据目录整体可拷贝迁移，不依赖云服务
  （定位功能例外：坐标取自系统定位服务，需系统授权，macOS 可能经由其 Wi-Fi 定位
  数据库；把坐标判定成地区与全部存储都在本机）
- **机器不裁决**：不自动判定法规废止与修改关系，一律标记待人工确认；不输出胜诉概率
- **代码与数据分离**：`data/` 可整体迁移，永不提交仓库

## 技术栈（对齐 OpenCourt）

| 项 | 说明 |
|---|---|
| 语言 | Go 1.27，纯 Go 无 CGO |
| 存储 | SQLite（`modernc.org/sqlite`，内置 FTS5），点查/全文检索/时间回溯/关系查询 |
| 形态 | **进程内 SDK**（上层直接 import，不默认暴露 HTTP 服务）+ 命令行工具 |
| 防篡改 | SHA-256 + 每日 manifest + Ed25519 签名（私钥独立存储，不进仓库） |

OpenCourt 通过 `import github.com/futuremeng/OpenLaw/sdk` 进程内调用，禁止直连数据库或让模型自行生成法条（开发文档 12.1）。

三项目各自可独立分发、通常一并安装，因此语料纪律是：**代码各自分发，语料只有一份；
本仓库是法规语料的唯一写入者（导入/确认/关系判定/schema 迁移），消费方一律只读打开**。
消费方不得触发迁移、不得改写 `meta`（详见 OpenCourt `docs/integration-model.md`；
本仓库侧待办 OL-7 只读入口、OL-8 版本协商见 [docs/tasks-opencourt-bridge.md](docs/tasks-opencourt-bridge.md)）。

## 四层架构（单向数据流，禁止反向写回）

```
原始层  data/pdf + data/provenance   ← 只读证据基准
  ↓
文本层  data/md                      ← 解析正文，条文携带版本/日期锚点
  ↓
索引层  data/db (SQLite + FTS5)      ← 点查、检索、时间回溯、关系
  ↓
能力层  sdk/ validate/ search/ …     ← 版本解析、引用校验、断链检测
```

## 目录结构

```text
OpenLaw/
  sdk/          # 进程内 SDK（OpenCourt 对接面：Result/Trace/错误码）
  store/        # schema.sql（全量 DDL + FTS5）、db、migrate
  ingest/       # 哈希、溯源 JSON、导入器（事务 + 回滚）
  parse/        # 条文拆分、日期标准化（左闭右开区间）、效力等级与地域保守名称推导
  geo/          # 内置行政区划词表（34 省级 + 346 地级 + 近似中心点）与离线就近判定
  validate/     # 六环节断链检测、manifest 签名、引用校验
  search/       # FTS5 检索（向量混合检索为后续）
  element/      # 构成要件加载/比对、脱敏
  cmd/
    openlaw-ingest/   # CLI：PDF → 哈希 → 溯源 → 文本层提取/拆分 → 入库 → 断链检测
    openlaw-fetch/    # CLI：显式触发的抓取（robots/白名单/大小限制 → 暂存区 → 人工确认；含公报批量两阶段模式）
    openlaw-compare/  # CLI：跨来源同一法律文件一致性核验（字节级 + 文本级双重复核）
    openlaw-pack/     # CLI：离线更新包 keygen / build（基础包按地域/法域/日期切分，-core 出精简核心包）/ verify /
                      #   import（台账幂等）/ archive（zip 归档）/ index·index-verify（签名目录）
    openlaw-scan/     # CLI：存量批量下载包盘点（zip/GBK 解码/SHA-256/文本探测/CSV 报告）
    openlaw-batch/    # CLI：从盘点报告批量导入存量（docx 正文提取/三层去重/版本链自动接续）
    openlaw-confirm/  # CLI：pending 语料人工确认（风险抽样/清单落判/条件批量，全程 review_log 审计）
    openlaw-element/  # CLI：构成要件导入与人工落判（OL-2；默认 dry-run，关联不到条文如实拒绝，
                      #   落判必须署名+依据，全程 review_log；导入一律 pending）
    openlaw-alias/    # CLI：法名别名表构建与巡检（OL-4；默认 dry-run，-apply 才写库，-csv 出巡检报告，
                      #   -stats/-lookup 只读；别名只取语料内可溯源信息，不生成）

    openlaw-level/    # CLI：flk 存量效力等级保守名称规则补标（默认 dry-run，-apply 写库留痕）
    openlaw-region/   # CLI：法规地域标引（名称/机关保守推导；默认 dry-run 出分类报告，-apply 只写高置信，-undo 按批次撤销，-check 一致性自检只报告，-stats/-review/-bulk 人工落判）
    openlaw-subject/  # CLI：部门法标引与文档形态补标（名称保守规则；默认 dry-run 出分类报告，-apply 部门法只写规则命中+形态全自动补判，-undo 按批次撤销）
    openlaw-eu-text/  # CLI：欧盟全文导入（Cellar representation 层 FORMEX XML 结构化条文，默认 dry-run；-probe 配额探测；-batch 队列批量：断点续传+连续限流熔断+CSV 批次报告）
    openlaw-stats/    # CLI：欧盟通道限流报表（只读聚合 import_log：按日 429 率/成功率/字节 + CELEX 归因；绝不联网）
    openlaw-us/       # CLI：美国官方通道（govinfo 批量清单拉取与留证 + USLM 全文解析入库 -ingest；robots fail-closed、限速 ≥2s；新条目待复核）
    openlaw-tw/       # CLI：全国法规数据库通道（law.moj.gov.tw sitemap 清单 + 详情页留证 + -ingest 离线留证解析入库；fail-closed 转人工；robots fail-closed、主机锁、限速 ≥2s；绑定用户代理出口）
    openlaw-govcn/    # CLI：gov.cn 官方法规库导入（行政法规库 + 国家规章库；人工清单 + 详情页合规抓取 + TRS 正文解析，默认离线）
    openlaw-govlist/  # CLI：国家规章库清单浏览采集（经本机 BrowserOS neo 人在环代理浏览官方列表页；默认离线、回环硬校验、限速护栏）
    openlaw-nmpa/     # CLI：国家药监局通道（nmpa.gov.cn 八栏目清单浏览 + 详情分块留证 + -ingest 离线解析入库；BrowserOS 真实浏览、WAF fail-fast、限速 ≥2s、新条目待复核；docs/sources-nmpa.md §5.1）
    openlaw-check/    # 每日哈希重算 + 签名校验 + 断链清单
    openlaw-coverage/ # CLI：台账覆盖报表（只读主库生成逐层级 coverage.csv：条目/未关联/待复核/已复核确认/驳回/缺失如实列；双恒等式内置核对；吸收自 lexifina 生成式台账，docs/upstream-lexifina.md）
    openlaw-refcheck/ # CLI：僵尸引用审计（现行条文指向已废止/已改号条文的证书式发现；
                      #   默认只读试采，-diff 报增量；-apply 落审计表，-undo 按批次撤销机器行）
    openlaw-group-merge/ # CLI：沿革组归并候选盘点（征求意见稿→正式版→修订版聚类；
                      #   默认只读试采出 CSV 报告，-apply 拒绝——归并确认必须走人工落判）
  desktop/      # 桌面客户端「开源法律法规数据库」（Wails v2；三栏：左列导航+筛选栏、
                #   中列面板列表、右列共享原文详情带一键纠正工具条；主工作区：关键词检索/
                #   按条件筛选/条文检索+修订沿革+沿革组（草案→正式版→修订版）/核验引用（粘贴一段引用即核验，六态逐态给下一步）；
                #   独立维护工作区（左列底部
                #   「维护法规库」入口，公众/专业模式切换已撤除）：库总览/
                #   智能审核（双智能体自审，人工只纠正例外）/地域标引/部门法标引（机器建议 → 人工落判，
                #   文档形态全自动只读）/引用审计（扫描只读产候选，缺陷由人工落判）/获取最新法规（原「数据采集与更新」）/
                #   离线更新包（导入控件唯一落点）；空库启动默认进入「初始化法规库」引导
                #   （官方数据包目录按地域/日期勾选安装，GitHub Releases 通道；离线包导入与
                #   逐条获取为兜底）；
                #   文案、渐进披露与
                #   界面结构遵守 docs/design-ui-language.md：每屏一个页头（处境一句话 + 主行动）、
                #   顶栏常驻当前位置与本机状态（法规库总数、待复核提醒、进行中的获取任务、
                #   当前地区）与外观/密度工具，左列导航挂实时计数，导航项与面板头带
                #   线性图标（图标只承载识别），法规构成用占比条给形状、深浅主题同一套令牌，
                #   主视图不出现 LIKE 通配符、命令行参数、ISO UTC 时间戳与 schema 版本号）；
                #   「按条件筛选」把法域、效力等级、部门法、地区、公布年代、时效状态、复核状态、
                #   来源做成左列同一筛选栏（顺序固定，见 docs/design-taxonomy.md §6），
                #   每个可选值挂分面计数（列表与计数同一 SQL 口径，随筛选实时联动），
                #   八个维度各为可折叠分面组（组头报「已选 X／N 项」，长维度默认收起并给出
                #   「显示全部」）；列表列与详情列各有面板头，如实报「显示 N / 共 M」，
                #   右列详情头提供字号与行宽阅读控制（显示层偏好，不改数据口径）；
                #   「智能审核」把双智能体（分类+核对）自审结果分三口径如实分列
                #   （智能体确认/人工确认/历史来源未记录），拿不准的进例外队列由人工
                #   一键确认或驳回（结论依据必填，进复核记录）；面板常驻一行期望管理：
                #   机器确认不等于官方认定；
                #   「库总览」除数字与构成外给出**复核兑现**（常用法规参考清单的已收录/
                #   已复核进度 + 缺失与未复核点名，并声明清单由本项目整理、不是官方认定）、
                #   数据来源与可信度卡、本机档位（只读查询版/数据维护版）与迁移留痕，
                #   折叠内给本机使用情况（首启漏斗、零命中检索率、人工吞吐、断链率——
                #   全部本机统计，不上传、不含检索词与案件内容）；
                #   `-edition reader` 只读查询版收起复核/标引/采集入口（隐藏入口不是权限边界）；
                #   「地域标引」面板把机器建议落判为
                #   人工结论（确认/改选地区/驳回/清除，一律署名+结论依据，批量先干跑计数）；
                #   「引用审计」面板扫描现行条文里指向已废止/已改号条文的引用（扫描只读不写库），
                #   候选经人工落判才算缺陷（确认缺陷/预期内/误报/清除，同样署名+依据、
                #   批量先干跑），每条带引文、版本链与溯源核验可回官方文件复验；
                #   地点定位为离线就近判定 + 手动选择 +
                #   试判定，真实定位需打包 .app（见 packaging/），法规按库中区划码过滤与显示
                #   （未标注的按名称推定并如实标注「（名称推定）」，条目行把缺失字段合并成
                #   一个「未标注 N 项」标记而不是逐字段重复）；
                #   与 CLI 同一代码路径；仅此壳需 CGO，
                #   核心库仍纯 Go。
                #   go build -tags desktop,production -o dist/openlaw-desktop ./desktop）
  packaging/    # macOS .app 打包：Info.plist（定位用途声明等）+ build-app.sh
                #   （组装 bundle、ad-hoc 签名、plutil/codesign 自检）
  data/         # 指向姊妹仓库 OpenLawData 的软链接（pdf/ md/ db/ backups/ provenance/
                #   logs/ manifest/ incoming/ 均在那边；本仓库不提交任何数据，
                #   接线见 OpenLawData/README.md）
  testdata/     # 样例法规与测试数据
  tests/acceptance/  # 端到端验收：导入 → 校验 → 篡改 → 断链
  corpus/       # 结构化语料层（条文级 JSONL + 交叉引用 + 检查报告；不入台账库）：
                #   drug-reg-lean/  # 药监法规 Lean 化语料层（2,074 件 38,311 条：
                #                   #   法律/行政法规/部门规章/指导原则、省级与分中心
                #                   #   文件、办事流程，及 2015/2020/2025 三版药典 12 件，
                #                   #   口径见目录内 CORRECTIONS/manifest/登记册）
  scripts/      # Python 辅助脚本（govmerge.py、missinglaw_formal_verify.py、
                #   build_drug_corpus.py 药监语料构建 / check_drug_corpus.py 语料校验门禁）
```

## 快速开始

> 部署与运维（二进制构建、数据目录迁移、签名私钥、OpenCourt 对接）见 docs/deploy.md。

```bash
# 前置：Go 1.22+（国内网络建议 GOPROXY=https://goproxy.cn,direct）
make test      # 全部测试（解析、日期边界、断链、哈希失败、脱敏、抓取策略）
make lint      # go vet + gofmt 门禁

# 抓取（显式触发，默认离线；只进暂存区，转人工确认）
go run ./cmd/openlaw-fetch -data data \
  -url https://www.npc.gov.cn/.../law.pdf -doc-id law_company_2018 \
  -allow-hosts www.npc.gov.cn

# 导入一份样例法规（跑通最小闭环）
mkdir -p data
go run ./cmd/openlaw-ingest -data data \
  -pdf testdata/fake_law.pdf -md testdata/law_company_2018.md \
  -doc-id law_company_2018 -law-id law_company -law-name 中华人民共和国公司法 \
  -version 2018修正 -effective 2018-10-26 -source-type 测试样例

# 每日校验：manifest 签名 + 断链清单
go run ./cmd/openlaw-check -data data -build-manifest -key ./keys/openlaw.key

# 法名别名表（简称→法规，OL-4）：先试采出报告，人工巡检后再写入
go run ./cmd/openlaw-alias -data data -csv /tmp/alias-report.csv
go run ./cmd/openlaw-alias -data data -apply
go run ./cmd/openlaw-alias -data data -lookup 《民法典》

# 欧盟法律元数据（Cellar SPARQL 官方开放入口；全文须人工保存 EUR-Lex）
go run ./cmd/openlaw-eu -data data -celex 32016R0679 -name 欧盟通用数据保护条例 -short-name GDPR
```

### 桌面端开发模式（热更新）

桌面端生产形态把前端 `go:embed` 进二进制，改一行前端也要重新构建；开发期用
`wails dev`（配置见 `desktop/wails.json`）：

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.0  # CLI 版本与 go.mod 对齐
make dev-desktop        # 等价于 cd desktop && wails dev
```

> `go install` 的产物落在 `$(go env GOPATH)/bin`；该目录不在 `PATH` 里时
> `make dev-desktop` 也会自行定位，无需手动导出 `PATH`。

- 前端直接从 `desktop/frontend/dist/` 磁盘直读：HTML/JS/CSS 改动即时热重载窗口；
- `desktop/` 下 `.go` 改动自动重编译并重启应用（重启而非热替换，内存状态不保留）；
- dev 模式自动开启 devtools；也可用浏览器访问 `http://localhost:34115` 调同一应用；
- dev 自动带 `-data ../data`（仓库根数据目录；可在 `desktop/wails.json` 的 `appargs` 调整）；
- 发版验证仍以 `go build -tags desktop,production` 门禁为准，dev 模式不能替代。

## SDK 调用示例（OpenCourt 侧）

> ⚠️ 上层应用打开语料**必须走只读入口**（OL-7 `sdk.OpenReadOnly`，尚未实现）。
> 下例的 `sdk.New` 是写入路径——它会执行 schema 迁移并回写 `meta.schema_version`，
> 只供本仓库自己的 CLI（ingest/confirm/pack/check）使用；消费方用它属于越权（隐患 H1/H2）。

```go
import "github.com/futuremeng/OpenLaw/sdk"

law, _ := sdk.New("./data")
res := law.CheckCitation("中华人民共和国公司法", "第二十六条",
    "公司股东滥用公司法人独立地位和股东有限责任……", "2018-05-01")

switch res.Status {
case sdk.StatusOK:        // 命中且一致
case sdk.StatusExpired:   // 版本已失效，给出当前有效版本
case sdk.StatusBrokenChain: // 无法溯源，禁止输出判错结论
}
```

## 来源合规边界

- **flk.npc.gov.cn（国家法律法规数据库）**：robots.txt 明确「禁止使用任何自动化工具、脚本、爬虫程序采集或复制网站数据」，代码层已列入硬禁止名单，**任何工具/脚本/浏览器自动化（含 RPA、宏、computer-use）驱动均不得访问该站**。
- **人工浏览器操作不在此限**：用户本人在浏览器中使用该站**自带的**检索与批量下载功能（检索页勾选下载、翻页），属网站设计用途内的手动使用；法律法规本身为公有领域作品（著作权法第 5 条），本地建库使用合法。下载文件放入 `data/incoming/` 后走正常导入闭环（溯源必填、pending 转人工、扫描件 OL-1009 转 OCR）。
- **人在环代理浏览（仅限 gov.cn 官方列表页）**：OpenCourt 内置智能体经 BrowserOS neo 驱动用户自己的真实浏览器，在 www.gov.cn 主站 robots 允许的官方列表页（行政法规库/国家规章库）点官方 UI 翻页浏览并收集清单（起点白名单、限速 ≥2s/页、审计留痕；见 OpenCourt `neutral/govlistassist.go`）——与人工浏览+导出等价，适用于本条；**绝不**程序化访问 sousuo/sousuoht 检索域或逆向 Athena 鉴权；**flk 等硬禁止站不适用本条**（其 robots 禁止一切自动化，含浏览器代理）。
- 礼貌约束：即便手动，也应按类别/年份分批、控制频次，不要连续高频连点。
- **共享**：法律法规官方文本为公有领域作品，下载后共享/分发合法（前提：获取方式正当）。推荐以签名更新包（`openlaw-pack build/verify/import`）形式共享，接收方可独立验证哈希与签名，防篡改防版本混乱；共享自有 schema 的客观事实字段（法名/日期/效力状态）无碍，但勿整套镜像来源方的数据库编排结构（汇编权益）。
- **欧盟（EUR-Lex/Cellar）**：EUR-Lex 网页有 WAF 挑战，只能人工浏览；但 Cellar（publications.europa.eu）是官方开放的程序化入口——SPARQL 元数据 + representation 层全文（expression→manifestation→item 四步链，GDPR 全文 XML 实测可下载，2026-10-25）均可自动化，须保守限速。EU 数据重使用须署名（© European Union）。详见 `docs/sources-eu.md`（元数据核实）与 `docs/sources-eu-text.md`（全文通道设计草案）。
- **美国（govinfo/eCFR/OLRC）**：联邦政府作品不受版权保护（17 U.S.C. §105）。govinfo（GPO）批量数据目录对自动化开放（robots 未禁 `/bulkdata`、`/content/` 并显式公布 sitemap 入口，2026-10-31 核实）；eCFR 网页有 CAPTCHA 墙、官方指定走开发者 API（其 robots 又禁全文端点——规章现行全文因此改走 govinfo ECFR 批量包）；uscode.house.gov 批量页对自动抓取 403（未证实前不开采集）。当前清单通道为 `openlaw-us -collection ECFR` 拉清单留证；全文经 `openlaw-us -ingest` 从批量包解出的 USLM 文件解析入库（法域 US、一律待复核）。详见 `docs/sources-us.md`（源核实）与 `docs/design-multi-jurisdiction.md`（多法域设计）。
- **全国法规数据库（law.moj.gov.tw）**：来源站自署「全國法規資料庫」（运营机关自署行政院法务部）；robots 对全站 `Disallow: /` 但显式 Allow 详情页与 sitemap，清单与详情页均可程序化（2026-11-28 经用户代理出口实查）；版权采「政府資料開放授權條款—第1版」。通道骨架 `openlaw-tw -sitemap/-fetch` 已落地（schema v15、清单/详情留证、限速 ≥2s、主机锁）；解析入库 `-ingest` 已开通并完成全量入库（2026-11-28，库内 5,465 条：7×TW憲法 + 5,458×TW法律，一律待复核，sources-tw.md §7.4）：离线只解析留证详情页（层级映射 fail-closed 转人工，缺留证只指引 -fetch 不联网，条目一律 pending）；界面与更新包未开通。本机直连不可达，可用性绑定用户代理出口。层级名取来源原文（憲法/法律/法規命令/行政規則/地方法規，UI 按原文显示）。详见 `docs/sources-tw.md`。
- **国家行政法规库（www.gov.cn/zhengce/xzfgk/）与国家规章库（www.gov.cn/zhengce/xxgk/gjgzk/）**：主站 robots 允许抓详情页（`/zhengce/` 不在 Disallow，站点并以 sitemap 欢迎机器索引），但检索/清单入口不得程序发现——sousuo.www.gov.cn robots `Disallow: /`，规章库 Athena 接口（sousuoht）另带 RSA 鉴权（**不得逆向**）。清单由用户浏览器浏览时经 `tools/govcn-xzfgk-export.user.js` / `tools/govgz-export.user.js` 导出（只整理已浏览页面），`openlaw-govcn -source xzfgk|gzk` 按清单合规抓取（限速 2s/页起、主机锁、import_log、HTML 留证、pending 人工闸口）。规章库条目按清单分类页签定 `部门规章`/`地方政府规章`（缺分类按发布机关保守归类，皆缺转人工）。法规/规章原文公有领域（著作权法第 5 条），不镜像站点汇编。详见 `docs/sources-govcn.md`。

## 项目边界（不做的事）

不自动判定法规废止与修改关系 · 不输出胜诉概率 · 不生成未经核验的案例 · 不提供云端多租户服务 · 不内置任何未授权抓取的法规全文（数据由用户自行导入）· 不替代律师和编辑的专业判断

## 许可证与文档

- 代码：Apache-2.0（见 [LICENSE](LICENSE)）
- 语料数据：[DATA-LICENSE.md](DATA-LICENSE.md)（法条原文公有领域；本项目汇编产物 CC BY 4.0；欧盟部分保留 © European Union 署名）；每个 lawdata 发布包内附副本
- 第三方依赖清单：[THIRD-PARTY-NOTICES.txt](THIRD-PARTY-NOTICES.txt)
- 免责声明：[DISCLAIMER.md](DISCLAIMER.md) · 贡献指南：[CONTRIBUTING.md](CONTRIBUTING.md) · 协作者与 AI 代理约束：[AGENTS.md](AGENTS.md)
- 面向使用者的说明（能做什么、不能做什么、数据从哪来、出问题怎么办）：[docs/user-guide.md](docs/user-guide.md)
- 架构：[docs/architecture.md](docs/architecture.md) · 数据字典：[docs/data-dictionary.md](docs/data-dictionary.md) · 接口：[docs/api.md](docs/api.md) · 界面语言与渐进披露：[docs/design-ui-language.md](docs/design-ui-language.md) · 发布：[docs/release-process.md](docs/release-process.md) · OpenCourt 对接桥待办：[docs/tasks-opencourt-bridge.md](docs/tasks-opencourt-bridge.md) · 地域标引写入设计（已批准 · 第 1–4 步已实施）：[docs/design-region-write.md](docs/design-region-write.md) · 引用审计与发布闸口设计（已批准 · P1–P3 已实施）：[docs/design-stale-ref-audit.md](docs/design-stale-ref-audit.md)
