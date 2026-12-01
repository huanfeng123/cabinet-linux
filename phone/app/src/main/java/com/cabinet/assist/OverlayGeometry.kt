package com.cabinet.assist

import kotlin.math.min
import kotlin.math.roundToInt

/** 使用真实窗口尺寸，不用 scaleX 缩放整个窗口，文字与触摸区域保持一致。 */
object OverlayGeometry {
    data class Layout(val width: Int, val left: Int, val board: Int, val right: Int, val spacing: Int) {
        val boardHeight: Int get() = (board * 134f / 124f).roundToInt()
    }

    fun compact(screenPx: Int, density: Float): Layout {
        val width = min((326 * density).toInt(), (screenPx - 16 * density).toInt().coerceAtLeast(1))
        val spacing = (16 * density).roundToInt().coerceAtMost(width / 4)
        val content = width - spacing
        val left = (content * 102f / 310).roundToInt()
        val right = (content * 84f / 310).roundToInt()
        return Layout(width, left, content - left - right, right, spacing)
    }

    fun clamp(position: Pair<Int, Int>, screen: Pair<Int, Int>, size: Pair<Int, Int>): Pair<Int, Int> =
        position.first.coerceIn(0, (screen.first - size.first).coerceAtLeast(0)) to
            position.second.coerceIn(0, (screen.second - size.second).coerceAtLeast(0))
}
