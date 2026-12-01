package com.cabinet.assist.ui

import android.view.View
import android.view.ViewGroup
import android.widget.LinearLayout
import com.cabinet.R
import com.cabinet.assist.OverlayGeometry
import kotlin.math.roundToInt

object OverlayCompactLayout {
    fun apply(view: View, screenWidth: Int): Int {
        val density = view.resources.displayMetrics.density
        val geometry = OverlayGeometry.compact(screenWidth, density)
        val root = view.findViewById<View>(R.id.overlay_root)
        val left = view.findViewById<View>(R.id.overlay_left_column)
        val right = view.findViewById<View>(R.id.overlay_right_column)
        val board = view.findViewById<View>(R.id.overlay_chess)
        val padding = (5 * density).roundToInt()
        root.setPadding(padding, padding, padding, padding)
        left.layoutParams = left.layoutParams.apply { width = geometry.left }
        val rightMargin = (2 * density).roundToInt()
        right.layoutParams = (right.layoutParams as LinearLayout.LayoutParams).apply {
            width = geometry.right
            marginStart = rightMargin
        }
        val boardGaps = geometry.spacing - 2 * padding - rightMargin
        board.layoutParams = (board.layoutParams as LinearLayout.LayoutParams).apply {
            width = geometry.board
            height = geometry.boardHeight
            marginStart = boardGaps / 2
            marginEnd = boardGaps - marginStart
        }
        root.layoutParams = root.layoutParams.apply { width = ViewGroup.LayoutParams.MATCH_PARENT }
        return geometry.width
    }
}
