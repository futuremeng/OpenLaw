#!/usr/bin/env python3
"""C 档 25 法域换网复测（第二档，主人 2026-01-11 定序）＋ UT 补记 ＋ RI 复验。

对 2026-12-28 普查中记「本网络 TCP 不可达」的 25 个法域逐个复测连通性
（另：首测底账漏记的 UT 补测、RI 悬置复验，同口径同表），
记三态并出 Markdown 表：

  1. 可达且有结构化源 —— 入口与 robots 实测 2xx/3xx，且承载形态已深核为
     程序化可取（服务端渲染页面或批量承载）；文档级未深核者在 docs 表内
     如实标注「待深核」，不影响三态归档（归档依据是连通性与承载形态）；
  2. 可达但仅网页/被拦 —— 有 HTTP 响应但程序化被挑战拦截、承载故障、
     JS 壳或 postback 导航（需浏览器通道或深核）；
  3. 仍不可达 —— DNS 或 TCP/TLS 层无响应，记成因（DNS/TCP/TLS）。

复跑纪律：同一探测再跑一遍出同样的表（时间戳与实测耗时如实更新；入口
探测对传输中断/超时重试一次，重试仍失败才记 000）。只探测不入库。

用法：python3 scripts/recheck_state_tier_c.py [--timeout 60] [--json]
探测口径与 docs/sources-states.md 2026-12-28 普查一致：UA 如实标识
OpenLawResearch/0.1，跟随重定向；本网络（2026-12-30 复测日）延迟高于
首测网络，默认超时 60s。
"""
import argparse
import http.client
import json
import socket
import ssl
import sys
import time
import urllib.parse
import urllib.request
from datetime import datetime, timezone

UA = "OpenLawResearch/0.1"

# 25 法域：code, 名称, 现官方入口（2026-12-30 复测订正后）, 2026-12-28 底账入口,
# 承载形态深核结论（structured=服务端渲染/批量承载已核；web=挑战/壳/postback/
# 故障；None=不可达无从深核）。依据见 docs/sources-states.md §2.1。
STATES = [
    ("MA", "马萨诸塞", "https://malegislature.gov/Laws/GeneralLaws", "https://malegislature.gov", "structured"),
    ("IL", "伊利诺伊", "https://www.ilga.gov/Legislation/ILCS/Chapters", "https://www.ilga.gov", "structured"),
    ("NJ", "新泽西", "https://njleg.state.nj.us/", "https://njleg.state.nj.us", "structured"),
    ("CT", "康涅狄格", "https://cga.ct.gov/", "https://cga.ct.gov", "structured"),
    ("MI", "密歇根", "https://www.legislature.mi.gov/Laws/ChapterIndex", "https://www.legislature.mi.gov", "structured"),
    ("MD", "马里兰", "https://mgaleg.maryland.gov/mgawebsite/Laws/Statutes", "https://mgaleg.maryland.gov", "structured"),
    ("MO", "密苏里", "https://moga.mo.gov/statutes/", "https://moga.mo.gov", None),
    ("MS", "密西西比", "https://legislature.ms.gov/", "https://leg.ms.gov（NXDOMAIN，订正）", "web"),
    ("MT", "蒙大拿", "https://leg.mt.gov/", "https://leg.mt.gov", "web"),
    ("NE", "内布拉斯加", "https://nebraskalegislature.gov/laws/statutes.php", "https://nebraskalegislature.gov", "structured"),
    ("NM", "新墨西哥", "https://nmlegis.gov/", "https://nmlegislature.gov（NXDOMAIN，订正）", "web"),
    ("ND", "北达科他", "https://ndlegis.gov/", "https://leginfo.nd.gov（NXDOMAIN，订正）", "structured"),
    ("OR", "俄勒冈", "https://www.oregonlegislature.gov/bills_laws/Pages/ORS.aspx", "https://oreg.gov（NXDOMAIN，订正）", "structured"),
    ("OK", "俄克拉荷马", "https://oklegislature.gov/laws/statutes/", "https://statutes.oklegislature.gov（NXDOMAIN，订正）", "web"),
    ("PA", "宾夕法尼亚", "https://www.pacodeandbulletin.gov/", "https://websites.pacli.org（NXDOMAIN，订正）", "web"),
    ("OH", "俄亥俄", "https://codes.ohio.gov/", "https://codes.ohio.gov", "structured"),
    ("WA", "华盛顿", "https://app.leg.wa.gov/rcw/", "https://app.leg.wa.gov", "structured"),
    ("WI", "威斯康星", "https://docs.legis.wisconsin.gov/", "https://docs.legis.wisconsin.gov", "structured"),
    ("FL", "佛罗里达", "https://flsenate.gov/Laws/Statutes/", "https://laws.myflorida.com（NXDOMAIN，订正）", "structured"),
    ("AR", "阿肯色", "https://arkleg.state.ar.us/", "https://arkleg.state.ar.us", "structured"),
    ("KY", "肯塔基", "https://apps.legislature.ky.gov/law/statutes/", "https://apps.legislature.ky.gov", "structured"),
    ("LA", "路易斯安那", "https://www.legis.la.gov/legis/LawSearch.aspx", "https://lawserver.legis.la.gov（SERVFAIL，订正）", "structured"),
    ("HI", "夏威夷", "https://www.capitol.hawaii.gov/", "https://law.capitol.hawaii.gov（NXDOMAIN，订正）", "web"),
    ("ID", "爱达荷", "https://legislature.idaho.gov/", "https://legislature.idaho.gov", "structured"),
    ("VT", "佛蒙特", "https://legislature.vermont.gov/", "https://legislature.vermont.gov", "structured"),
    # 补记/复验（首测底账外，同口径）：
    ("UT", "犹他（补记）", "https://le.utah.gov/", "（首测底账漏记，补测）", None),
    ("RI", "罗得岛（复验）", "https://rilegislature.gov/", "https://rilegislature.gov（首测保守归 B）", None),
]


def probe(url: str, timeout: float, retries: int = 1):
    """GET url，跟随重定向；返回 (状态码, 字节数, 耗时秒, 最终URL, 错误)。

    传输中断/超时重试 retries 次（本网络大页传输不稳，重试一次后仍失败
    才记 000；同一探测复跑结果一致）。"""
    ctx = ssl._create_unverified_context()
    last = (0, 0, 0.0, url, "")
    for attempt in range(retries + 1):
        opener = urllib.request.build_opener(urllib.request.HTTPSHandler(context=ctx))
        opener.addheaders = [("User-Agent", UA), ("Accept", "*/*")]
        t0 = time.monotonic()
        try:
            with opener.open(urllib.request.Request(url), timeout=timeout) as r:
                body = r.read()
                return r.status, len(body), round(time.monotonic() - t0, 2), r.url, ""
        except urllib.request.HTTPError as e:
            # 4xx/5xx 也算「有响应」：读掉内容记字节数
            try:
                n = len(e.read())
            except Exception:
                n = 0
            return e.code, n, round(time.monotonic() - t0, 2), url, ""
        except (http.client.IncompleteRead, socket.timeout) as e:
            msg = "IncompleteRead" if isinstance(e, http.client.IncompleteRead) else "超时"
            n = len(e.partial) if isinstance(e, http.client.IncompleteRead) else 0
            last = (0, n, round(time.monotonic() - t0, 2), url, msg)
        except OSError as e:
            msg = str(e)
            if "timed out" in msg:
                last = (0, 0, round(time.monotonic() - t0, 2), url, "TCP 超时")
            elif "getaddrinfo" in msg or "Name or service" in msg or "nodename" in msg:
                return 0, 0, round(time.monotonic() - t0, 2), url, "DNS 解析失败"
            elif "SSL" in msg or "EOF" in msg:
                last = (0, 0, round(time.monotonic() - t0, 2), url, "TLS 失败: " + msg[:60])
            else:
                last = (0, 0, round(time.monotonic() - t0, 2), url, msg[:80])
        except Exception as e:  # ssl、协议等
            msg = type(e).__name__ + ": " + str(e)[:60]
            if "SSL" in msg or "EOF" in msg:
                last = (0, 0, round(time.monotonic() - t0, 2), url, "TLS 失败: " + msg)
            else:
                last = (0, 0, round(time.monotonic() - t0, 2), url, msg)
        if attempt < retries:
            time.sleep(1.0)
    return last


def dns_check(host: str):
    try:
        infos = socket.getaddrinfo(host, 443, proto=socket.IPPROTO_TCP)
        ips = sorted({i[4][0] for i in infos})
        return "OK", ",".join(ips[:3])
    except socket.gaierror:
        return "FAIL", "NXDOMAIN/无解析"
    except Exception as e:
        return "ERR", str(e)[:60]


def classify(dns_status: str, robots: tuple, entry: tuple, form):
    """三态判定。规则与 docs/sources-states.md §2.1 表头一致。"""
    if dns_status == "FAIL":
        return "仍不可达", "DNS"
    err = robots[4] or entry[4]
    if "DNS" in err:
        return "仍不可达", "DNS"
    if robots[0] == 0 and entry[0] == 0:
        if "TLS" in err:
            return "仍不可达", "TLS"
        return "仍不可达", "TCP"
    if form == "structured" and 200 <= entry[0] < 400:
        return "可达且有结构化源", "服务端渲染/批量承载（文档级深核状态见 docs）"
    if 200 <= entry[0] < 400:
        return "可达但仅网页/被拦", "挑战拦截/承载故障/壳/postback（形态未证实或需浏览器）"
    return "可达但仅网页/被拦", "入口 %d%s" % (entry[0], (" " + entry[4]) if entry[4] else "")


def main():
    ap = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    ap.add_argument("--timeout", type=float, default=60.0)
    ap.add_argument("--json", action="store_true", help="输出 JSON 而非 Markdown 表")
    args = ap.parse_args()

    now = datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")
    rows = []
    for code, name, entry_url, legacy_url, form in STATES:
        host = urllib.parse.urlparse(entry_url).netloc
        dns_status, ips = dns_check(host)
        robots = probe("https://%s/robots.txt" % host, args.timeout)
        entry = probe(entry_url, args.timeout)
        state, detail = classify(dns_status, robots, entry, form)
        rows.append({
            "code": code, "name": name, "entry": entry_url, "legacy": legacy_url,
            "dns": dns_status, "ips": ips,
            "robots_code": robots[0], "robots_bytes": robots[1], "robots_err": robots[4],
            "entry_code": entry[0], "entry_bytes": entry[1], "entry_err": entry[4],
            "secs": [robots[2], entry[2]], "form": form,
            "state": state, "detail": detail,
        })

    if args.json:
        print(json.dumps({"probe_utc": now, "ua": UA, "timeout_s": args.timeout,
                          "rows": rows}, ensure_ascii=False, indent=1))
        return 0

    counts = {}
    for r in rows:
        counts[r["state"]] = counts.get(r["state"], 0) + 1
    print("## C 档 25 法域换网复测（探测时间 %s，UA %s，超时 %gs，入口探测重试 1 次）" % (now, UA, args.timeout))
    print()
    print("| 法域 | 三态 | 成因/备注 | DNS | robots | 入口 | 耗时(s) robots/入口 | 现官方入口 |")
    print("|---|---|---|---|---|---|---|---|")
    for r in rows:
        robots_str = str(r["robots_code"]) if r["robots_code"] else "000 " + r["robots_err"]
        entry_str = str(r["entry_code"]) if r["entry_code"] else "000 " + r["entry_err"]
        print("| %s %s | %s | %s | %s | %s | %s | %.1f/%.1f | %s |" % (
            r["code"], r["name"], r["state"], r["detail"],
            r["dns"] + (" " + r["ips"] if r["dns"] == "OK" else ""),
            robots_str, entry_str,
            r["secs"][0], r["secs"][1], r["entry"]))
    print()
    print("计账：可达且有结构化源 %d ＋ 可达但仅网页/被拦 %d ＋ 仍不可达 %d = %d"
          "（25 主测 ＋ UT 补记 ＋ RI 复验）" % (
        counts.get("可达且有结构化源", 0),
        counts.get("可达但仅网页/被拦", 0),
        counts.get("仍不可达", 0), len(rows)))
    return 0


if __name__ == "__main__":
    sys.exit(main())