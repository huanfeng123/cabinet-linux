package com.cabinet.assist.ui

import android.app.Activity
import android.content.ClipData
import android.content.ClipboardManager
import android.content.Context
import android.content.Intent
import android.net.Uri
import android.os.Build
import android.widget.Button
import android.widget.TextView
import android.widget.Toast
import androidx.appcompat.app.AlertDialog
import com.cabinet.BuildConfig
import com.cabinet.R
import com.cabinet.assist.AssistConfig
import com.cabinet.assist.DiagnosticText
import com.cabinet.assist.ProjectInfo
import com.cabinet.assist.RLog

object ProjectLinks {
    fun attach(activity: Activity) {
        activity.findViewById<TextView>(R.id.tv_project_description).text = ProjectInfo.DESCRIPTION
        activity.findViewById<Button>(R.id.btn_project_github).setOnClickListener { open(activity) }
        activity.findViewById<Button>(R.id.btn_diagnostic_logs).setOnClickListener { diagnostics(activity) }
    }

    fun open(activity: Activity) {
        runCatching { activity.startActivity(Intent(Intent.ACTION_VIEW, Uri.parse(ProjectInfo.URL))) }
            .onFailure {
                AlertDialog.Builder(activity).setTitle("项目主页")
                    .setMessage("${ProjectInfo.URL}\n\n请用浏览器打开；私有仓库需登录有权限的 GitHub 账号。")
                    .setNegativeButton("关闭", null)
                    .setPositiveButton("复制地址") { _, _ ->
                        val clipboard = activity.getSystemService(Context.CLIPBOARD_SERVICE) as ClipboardManager
                        clipboard.setPrimaryClip(ClipData.newPlainText("项目地址", ProjectInfo.URL))
                        Toast.makeText(activity, "项目地址已复制", Toast.LENGTH_SHORT).show()
                    }.show()
            }
    }

    private fun diagnostics(activity: Activity) {
        val config = AssistConfig(activity)
        val text = DiagnosticText.redact(buildString {
            appendLine("内阁 Linux · ${BuildConfig.VERSION_NAME}")
            appendLine("${Build.MANUFACTURER} ${Build.MODEL} · Android ${Build.VERSION.RELEASE}")
            appendLine("服务器：${config.serverUrl}")
            appendLine("项目：${ProjectInfo.URL}")
            appendLine("—— 最近诊断 ——")
            append(RLog.snapshot().takeLast(100).joinToString("\n").ifBlank { "暂无日志，请先测试连接或启动识别。" })
        })
        AlertDialog.Builder(activity).setTitle("诊断日志（已隐藏凭据）").setMessage(text)
            .setNegativeButton("关闭", null)
            .setPositiveButton("分享日志") { _, _ ->
                val intent = Intent(Intent.ACTION_SEND).apply {
                    type = "text/plain"
                    putExtra(Intent.EXTRA_SUBJECT, "Cabinet Linux 诊断日志")
                    putExtra(Intent.EXTRA_TEXT, text)
                }
                runCatching { activity.startActivity(Intent.createChooser(intent, "分享诊断日志")) }
                    .onFailure { Toast.makeText(activity, "未找到可分享的应用", Toast.LENGTH_SHORT).show() }
            }.show()
    }
}
