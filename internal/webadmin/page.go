package webadmin

import "html/template"

var page = template.Must(template.New("admin").Parse(`<!doctype html>
<html lang="zh-CN"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>Cabinet · 服务后台</title>
<style>body{font:16px system-ui;background:#f3f5f8;color:#172033;margin:0;padding:24px}main{max-width:720px;margin:auto}section{background:white;padding:24px;border-radius:16px;margin:18px 0}img{max-width:100%;height:auto}code{overflow-wrap:anywhere}h1{font-size:26px}p{line-height:1.7}a{color:#245ac8}pre{white-space:pre-wrap;overflow-wrap:anywhere}</style>
<main><h1>Cabinet 服务后台</h1><section><h2>安卓扫码连接</h2>
<p>在原版 Cabinet 安卓客户端中打开“扫一扫”，扫描下方二维码。手机与服务器需要网络互通。</p>
<img src="/qr.png" alt="安卓客户端配对二维码" width="384" height="384">
<p>服务地址：<code>{{.URL}}</code></p>
<p>证书指纹：<code>{{.Fingerprint}}</code></p>
<p>同一手机访问时，可复制下方配对链接，在客户端中导入：</p><pre>{{.Link}}</pre>
<p>二维码包含配对令牌，请勿公开分享。录屏与悬浮窗权限仍在安卓客户端中授权。</p>
</section><section><h2>服务状态</h2><p><a href="/api/status">查看当前引擎状态与手机连接</a>（刷新更新）</p>
<p>算力参数可直接在原安卓客户端中调整，服务端保存后重启仍有效。</p></section></main></html>`))
