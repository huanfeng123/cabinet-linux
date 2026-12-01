package com.cabinet.assist

import org.junit.Assert.*
import org.junit.Test

class OverlayGeometryTest {
    @Test fun `主窗在不同密度和窄屏下始终完整入屏`() {
        for (density in listOf(1f, 2f, 3f)) {
            for (screenDp in listOf(280, 320, 360, 393, 480)) {
                val screen = (screenDp * density).toInt()
                val layout = OverlayGeometry.compact(screen, density)
                assertTrue(layout.width <= screen - (16 * density).toInt())
                assertEquals(layout.width, layout.left + layout.board + layout.right + layout.spacing)
                assertTrue(layout.board > 0)
                assertTrue(layout.width <= (326 * density).toInt())
            }
        }
    }
    @Test fun `旧位置和拖动超界会钳回可用屏幕`() {
        assertEquals(0 to 50, OverlayGeometry.clamp(-300 to 50, 320 to 600, 304 to 170))
        assertEquals(16 to 430, OverlayGeometry.clamp(900 to 900, 320 to 600, 304 to 170))
        assertEquals(0 to 0, OverlayGeometry.clamp(20 to 40, 200 to 100, 326 to 170))
    }
}
