package com.cabinet.assist.ui

import android.os.SystemClock
import android.view.MotionEvent
import org.junit.Assert.*
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.Robolectric
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config

@RunWith(RobolectricTestRunner::class)
@Config(sdk = [28])
class OverlayDetailDragTest {
    @Test fun `详情窗接收完整触摸序列并恢复拖动状态`() {
        Robolectric.buildActivity(AssistActivity::class.java).setup().use { controller ->
            val view = OverlayDetailView(controller.get())
            val states = mutableListOf<Boolean>()
            view.onDragStateChange = { states.add(it) }
            val now = SystemClock.uptimeMillis()
            fun touch(action: Int, x: Float): Boolean {
                val event = MotionEvent.obtain(now, now + action * 16L, action, x, 20f, 0)
                return try { view.dispatchTouchEvent(event) } finally { event.recycle() }
            }
            assertTrue("DOWN 必须被消费，否则后续滑动不会送达", touch(MotionEvent.ACTION_DOWN, 20f))
            touch(MotionEvent.ACTION_MOVE, 150f)
            touch(MotionEvent.ACTION_UP, 150f)
            assertEquals(listOf(true, false), states)
        }
    }
}
