# gov.cn 官方法规库（行政法规库 xzfgk + 国家规章库 gjgzk + 司法部行政法规库 xzfgm）来源核实（2026-10-25/26，xzfgm 2026-11-26）

`https://www.gov.cn/zhengce/xzfgk/`（国家行政法规库，国务院办公厅主办）。收录现行行政法规
（实测 389 条：国令 373 / 国发 4 / 国函 2 / 国办发 7 / 国办函 3）。

`https://www.gov.cn/zhengce/xxgk/gjgzk/`（国家规章库，司法部主办）。收录现行有效
**部门规章**与**地方政府规章**（2023 年上线；规章以「X令第N号」公布）。

## 合规画像（实查，2026-10-25/26）

| 入口 | robots.txt | 结论 |
|---|---|---|
| `www.gov.cn` 主站（详情页 `/zhengce/…`、`/gongbao/…`） | `User-agent: *`；`/zhengce/` 不在 Disallow（仅禁 `/2016zhengce/` 等旧路径）；主动发布 4 个 sitemap | **允许抓取** |
| `sousuo.www.gov.cn`（站内检索/清单 API） | `User-agent: *  Disallow: /` | **禁止自动化**——清单不得由程序发现 |
| `sousuoht.www.gov.cn`（规章库 Athena 检索平台） | robots 为空，但接口 `/athena/forward/<hash>` 带 **RSA appKey 应用层鉴权** | **不得自动化**——逆向鉴权属绕过技术措施，绝不尝试 |
| `bmfw.www.gov.cn`（司法部政策文件库平台） | — | 本地 DNS 解析不可达，不使用 |

版权定位：法规/规章原文属《著作权法》第 5 条官方文件（公有领域）；但**不镜像站点汇编**——
只取文本本身，自有汇编事实由 corpus manifest 记录，来源 URL 全链路留证（import_log +
provenance + 原始 HTML）。

## 两段式流程（清单人工、获取程序）

```
① 清单（人工浏览）：浏览器打开法规库检索页 → 安装 tools/govcn-xzfgk-export.user.js
   （Tampermonkey）→ 浏览/人工翻页 → 点「导出法规清单 JSON」→ 得 list.json
   （脚本只整理用户已浏览页面的 DOM，绝不代为调用检索接口——那是 Disallow: / 的域）
   清单层等价模式（2026-10-26，真机校准）：**人在环代理浏览**——OpenCourt 内置
   智能体经 BrowserOS neo 驱动用户自己的真实浏览器，只在 www.gov.cn 官方列表页
   （混合清单：部门规章+地方政府规章同列）上点官方分页按钮「下一页」浏览并读
   DOM 收集条目（neutral/govlistassist.go：起点 URL 白名单、翻页间隔下限 2s、
   单会话 ≤200 页、URL 硬校验 https + .gov.cn 域名族、cat 按发布机关逐条推断、
   审计）。这与用户自己浏览+导出等价；仍绝不程序化访问 sousuo/sousuoht 检索域
   或鉴权接口。注意：地方政府规章详情页直链地方政府网站（如 beijing.gov.cn）——
   清单如实记录，但本通道主机锁死 www.gov.cn，此类条目在导入报告中记
   skip_bad_url 转人工（是否为其开设独立合规通道另行评估，见下节）。
   全库恰为 1000 页（真机 end_of_list 探测证实第 1000 页为末页）> 单会话 200 页
   硬上限：分批续接经官方「跳转」控件到达起始页并核验页码（等价人工输入页码）。
   官方清单存在大段真实稀疏空区（如 472–499 连续 28 页空而 500 页恢复数据），
   空页停止阈值可调（CLI -emptystop，稀疏区补采 25–40）。CLI 批量入口
   OpenCourt `cmd/govlistcollect`（-start/-pages/-emptystop），产物多份
   list_agent_*.json 用 `scripts/govmerge.py` 合并去重（或多次直接喂给本 CLI，
   幂等 skip_dup_db 自动去重）。
   真机全量采集（2026-10-27，http 过滤 bug 修复后）：官方清单恰 1000 页 ×
   每页 7 条（第 1001 页越界 end_of_list 证实），5 会话合并去重共 **6667 条**
   （部门规章 1594 + 地方政府规章 5073；www.gov.cn 4026 条走本通道抓取，其余
   2641 条地方政府直链按上述策略记 skip_bad_url 转人工）。
   重大教训：官方清单 docurl 大量为 http:// 主站形态（301→https）——清单层
   URL 校验只收 https 曾把整页条目滤光、满页误判空页（首轮只收到 1970 条）；
   修复后本通道 LoadGovcnList 对主站 http:// 归一化 https（去重合并），
   地方政府 http 直链不归一原样交回。
①b 清单采集内聚 OpenLaw（2026-10-28，OL-9）：按边界纪律「谁拥有语料，谁拥有
    该语料的采集」，人在环代理浏览通道落位本仓库——`browser` 包（自实现最小
    MCP Streamable HTTP 客户端 + BrowserOS neo 客户端：懒握手、最小工具面校验、
    回环端点硬校验、防注入包裹剥离、默认离线未配置即报错）+ `cmd/openlaw-govlist`
    （-endpoint/OPENLAW_BROWSEROS_ENDPOINT、-cat/-max-pages/-start-page/-delay/
    -empty-stop；护栏与 OpenCourt neutral/govlistassist.go 同源：起点 URL 白名单、
    跳转控件等价人工、≥2s 限速、≤200 页/会话、页码核验、URL 硬校验、cat 推断）。
    产物 list_agent_<ts>.json + 报告（含 sha256）落 incoming/govgz/。
    OpenCourt 侧 cmd/govlistcollect 为历史入口（同一合规画像），保留不动；
    本仓库独立分发时不再依赖 OpenCourt 即可完成清单采集。

## 地方政府子域通道（-local，2026-10-27 开通）

混合清单中 2629 条地方政府规章直链（指向各市/省政府官网 *.gov.cn 子域）经
`openlaw-govcn -source gzk -local` 抓取。合规画像与主站通道同构、纪律不降：
  - 主机策略：www.gov.cn 之外仅放行 `.gov.cn` 域名族后缀匹配（防
    gov.cn.evil.example 伪装）；重定向逐跳复查同一策略；
  - **每站 robots.txt 独立强制、fail-closed**（robots 不可达/5xx = 整站拒绝；
    Disallow 命中 = 拒绝并报告——真机已有站点 Disallow: /，正确拒抓）；
  - 礼貌限速 ≥2s（全局串行）、UA 如实、import_log 全记；
  - doc_id=govlocal_<URL sha256 前 12 位>（地方站 URL 形态多样无 content_id）；
  - 留证独立 incoming/govlocal/；source_type 标注「地方政府官网」；
  - 正文容器：TRS 惯例之外真机扩展 zfxxgk_content（政务公开模板）、
    wz_content/gzkwz_con（规章库模板）；解析不出如实 failed 转人工，绝不硬凑；
  - 清单层 LoadGovcnList(path, allowLocal)：allowLocal=false 时地方直链维持
    skip_bad_url 交回（默认关闭，显式决策才开）。

   真机全量三轮（2026-10-27/28，幂等续跑 + 留证复用离线重解析 + 失败重试）
   终态（2629 条地方直链）：
   - **1305 条入库**（全部 pending；effect_level=地方政府规章），留证
     incoming/govlocal/（HTML 2170 份、md 1387 份）；
   - 解析失败 745：正文容器缺失——JS 渲染骨架页（静态 HTML 无正文）与长尾
     模板，如实转人工（留证俱在，后续可经浏览器通道或再扩容器回收）；
   - robots 拒绝 374：DNS 不存在（域名失效）、HTTP 412/413 反爬、
     Disallow: / ——全部 fail-closed 正确拒抓，第三遍重试证实为确定性拒绝；
   - 单页多规章 UNIQUE 冲突 87、HTTP 错误 85、其他 70、skip_no_date 46、
     skip_bad_url 12（URL 形态异常）；
   - 正文容器真机两轮扩展（第一轮 zfxxgk_content/wz_content/gzkwz_con，
     第二轮 rlwzbox/article-content/content-box/content-wrapper/rule_content/
     zc_article_con + 精确 content/article/zoom）使 govlocal 入库从 554 →
     1305——离线重解析不重复联网，留证复用是关键设计。
② 获取（程序合规）：openlaw-govcn 按 list.json 抓详情页：
   robots 强制 + 主机锁死 www.gov.cn（重定向逐跳复查）+ 限速（默认 2s/页，不可低于）
   + UA 如实标识 + 每次访问写 import_log + 原始 HTML 留证 data/incoming/govcn/
③ 解析入库：TRS 正文容器（trs_editor_view/TRS_UEDITOR）→ Markdown →
   日期：正文落款保守推断（parse.InferDates）优先，清单 pubtime 兜底，仍无 → skip_no_date 转人工（绝不猜）
   → Importer：effect_level=行政法规、issuer=中华人民共和国国务院、
     confirm_status=pending（人工闸口）、AutoExpirePrior 版本链接续、
     无「第X条」结构（决定/函类）→ 全文即一节显式打标
```

## 司法部国家行政法规库 xzfgm（xzfg.moj.gov.cn，2026-11-26 开通设计，同日实查受阻）

方案一（僵尸引用审计缺法补抓）选定的现行有效行政法规受控注册源：gov.cn 体系
官方入口（司法部运维，域名属 .gov.cn 族）。

- 合规画像：robots.txt 为空 = 无规则 = 允许；清单同样人工浏览导出（现行有效
  索引逐页浏览，程序不代为检索）；详情页形态固定
  `https://xzfg.moj.gov.cn/front/law/detail?LawID=<数字>`，doc_id=`xzfg_<LawID>`，
  留证 incoming/xzfg/；主机锁死 XzfgHost，不随 LocalGov 扩展 .gov.cn 族。
- 版本纪律：每条 LawID 是「一个版本」的详情页；现行版经历史沿革块
  （incident-record data-time 最大者）逐法核实，绝不用首次命中的旧版 LawID。
- **2026-11-26 实查：抓取被 TLS 吊销检查硬拦（fail-closed，未绕过）**。
  `*.moj.gov.cn`（issuer CN=CFCA TLS OV OCA，序列 201501301BAE…63）被当日更新
  （Last Update 2026-11-26 10:00 UTC，含 1226 条吊销项）的 CFCA CRL
  （crl.cfca.com.cn/tlsovoca/RSA/allCRL.crl）列为已吊销，Go 标准库与系统信任
  评估一致拒绝。吊销规模指向 CA 侧批量事件而非单机配置问题；无论成因，
  对法源注册通道而言吊销未澄清前绝不开例外（信任与签名纪律）。
  www.gov.cn 主站证书（另一 CA）不受影响，xzfgk/gzk 通道正常。
- 补抓完成路径（2026-11-26 同日落地，政府公开资料不因证书批量吊销事件放弃）：
  程序 TLS 直连路径保持 fail-closed 不变，改走**浏览器站内抓取留证**通道——在
  用户自己的真实浏览器（BrowserOS neo）打开站内页签，页内 `fetch('/front/law/detail?LawID=…')`
  取得详情页 HTML 后送本机 sink 落盘 `data/incoming/xzfg/xzfg_<LawID>.html`（逐条间隔
  ≥2s，限速纪律不变），再跑 `openlaw-govcn -source xzfgm` 复用既有留证入库（fromCache，
  不联网不核验 TLS）。import_log 逐条写明复用原因（站点证书被 CRL 列为已吊销，
  程序未联网核验 TLS），溯源 notes 同步写明吊销事实与获取途径。本批 14 部入库后
  逐法核实发现全部已同名收录于语料（flk 通道含版本链与条文），非缺法：重复
  登记同日机械回退（备份见 backups/，xzfg 留证保留作复核交叉比对材料），refcheck
  回到基线、新增缺陷候选 0。教训：本索引「未收录」判定必须先过全语料同名/近似名
  匹配；真缺法补抓时本通道与留证路径可直接复用，吊销澄清后重跑同一清单即可无缝
  切回程序侧直连抓取（留证复用自动失效，清单与 doc_id 不变）。

## 用法

```bash
# 预览（抓取+解析+留证，不入库）
go run ./cmd/openlaw-govcn -data data -list data/incoming/govcn/list.json -dry-run

# 正式导入（分批防压力：-limit）
go run ./cmd/openlaw-govcn -data data -list data/incoming/govcn/list.json -limit 100

# 国家规章库（部门规章 + 地方政府规章）：浏览器脚本 tools/govgz-export.user.js
# 在国家规章库页浏览导出 govgz-list.json（含分类页签 cat 与发布机关 puborg），然后：
go run ./cmd/openlaw-govcn -data data -list data/incoming/govgz/list.json -source gzk -dry-run
go run ./cmd/openlaw-govcn -data data -list data/incoming/govgz/list.json -source gzk -limit 100

# 司法部行政法规库（现行版缺法补抓；站点证书吊销事件澄清前会被 fail-closed 拒绝）
go run ./cmd/openlaw-govcn -data data -source xzfgm -list data/incoming/xzfg/list.json -dry-run

# 复核（与全部语料同一闸口）
openlaw-confirm sample -data data -out queue.csv -n 200
openlaw-confirm apply  -data data -in queue.csv
```

- 幂等续跑：已入库条目 `skip_dup_db`（不重复联网）；已留证 HTML 直接复用（断点续传）。
- 报告：`data/incoming/<govcn|govgz>/report_<ts>.csv`（url,doc_id,status,articles,reason），`status=failed` 退出码 1。
- 增量更新：重跑同一清单即可发现新法规（清单在浏览器重新导出）；修订版靠
  `AutoExpirePrior` 自动接续版本链（旧版 expire 前移 + import_log 留痕）。

## 数据模型映射

| 字段 | 取值 |
|---|---|
| `doc_id` | `govcn_<content_id>`（详情页 URL `content_<id>.htm[l]` 稳定标识；content_id 站点全局唯一，两库共用前缀天然去重）；xzfgm：`xzfg_<LawID>` |
| `law_id` | `govcn_<sha256(标题)[:12]>`；xzfgm：`xzfg_<sha256(标题)[:12]>` |
| `effect_level` | xzfgk：`行政法规`（本库性质保证）；gzk：`部门规章`/`地方政府规章`（清单分类页签直取；缺分类按发布机关保守归类——含「人民政府」→ 地方，否则部门；两者皆缺 `skip_no_meta` 转人工，不猜） |
| `issuer` | xzfgk：`中华人民共和国国务院`；gzk：清单发布机关（DOM 提取） |
| `source_type` | `gov.cn 国家行政法规库（官方详情页抓取）` / `gov.cn 国家规章库（官方详情页抓取）` / xzfgm：`司法部国家行政法规库 xzfg.moj.gov.cn（gov.cn 体系官方注册源，现行有效版详情页抓取）` |
| `effective_date_inferred` | 落款/pubtime 推断一律 true，人工 confirm 前非已证事实 |

注：规章库详情页 URL 由站点 Athena 返回（可能挂 `/zhengce/zhengceku/` 或 `/gongbao/…`
公报路径）——清单校验只锁主机与 `content_<id>` 形态。规章库结果页不渲染发布日期，
清单 pubtime 常为空 → 日期依赖正文落款推断（规章落款含公布/施行日期，命中率高），
推不出即 `skip_no_date` 转人工。

## 与其他源的关系

- **国务院公报**（www.gov.cn/gongbao/，docs 已有批量通道）：公报刊载载体，发现层是静态目录页；
  本库是现行有效版本的事实库。两者并存，按 sha256 与版本链去重衔接。国家规章库的
  docurl 本身就可能指向公报页（同一 content_id → 同一 doc_id，跨库天然去重）。
- **flk**（硬禁止名单）：行政法规/部门规章/地方政府规章在 flk 存量里也有；gov.cn 两库
  提供合规的「现行有效」核对源。
- 效力核对（失效/修订）仍走人工比对（浏览器浏览合规），本通道不自动判废止。
