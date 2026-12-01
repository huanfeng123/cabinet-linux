package com.cabinet.assist.ui

import android.content.Context
import android.os.Build
import android.util.DisplayMetrics
import android.view.View
import android.view.WindowInsets
import android.view.WindowManager
import com.cabinet.assist.OverlayGeometry

/** 使用系统可用区域，避开状态栏、导航栏与刘海。 */
object OverlayWindowFit {
    fun available(context: Context): Pair<Int, Int> {
        val wm = context.getSystemService(Context.WINDOW_SERVICE) as WindowManager
        if (Build.VERSION.SDK_INT >= 30) {
            val metrics = wm.currentWindowMetrics
            val insets = metrics.windowInsets.getInsetsIgnoringVisibility(
                WindowInsets.Type.systemBars() or WindowInsets.Type.displayCutout(),
            )
            return (metrics.bounds.width() - insets.left - insets.right).coerceAtLeast(1) to
                (metrics.bounds.height() - insets.top - insets.bottom).coerceAtLeast(1)
        }
        val metrics = DisplayMetrics()
        @Suppress("DEPRECATION")
        wm.defaultDisplay.getMetrics(metrics)
        return metrics.widthPixels to metrics.heightPixels
    }

    fun clamp(view: View, params: WindowManager.LayoutParams) {
        val size = (view.width.takeIf { it > 0 } ?: params.width.coerceAtLeast(0)) to view.height
        val position = OverlayGeometry.clamp(params.x to params.y, available(view.context), size)
        params.x = position.first
        params.y = position.second
    }

    fun fit(view: View, params: WindowManager.LayoutParams, wm: WindowManager) {
        clamp(view, params)
        runCatching { wm.updateViewLayout(view, params) }
    }
}
