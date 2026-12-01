package com.cabinet.assist.ui

import android.content.Intent
import android.widget.Button
import androidx.appcompat.app.AlertDialog
import com.cabinet.R
import com.cabinet.assist.ProjectInfo
import org.junit.Assert.*
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.Robolectric
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf
import org.robolectric.annotation.Config
import org.robolectric.shadows.ShadowDialog

@RunWith(RobolectricTestRunner::class)
@Config(sdk = [28])
class ProjectLinksActivityTest {
    @Test fun `首次打开首页即可访问 GitHub 无需先更换背景`() {
        Robolectric.buildActivity(AssistActivity::class.java).setup().use { controller ->
            val activity = controller.get()
            assertTrue(activity.findViewById<Button>(R.id.btn_project_github).performClick())
            val intent = shadowOf(activity).nextStartedActivity
            assertNotNull("GitHub 按钮必须打开浏览器", intent)
            assertEquals(Intent.ACTION_VIEW, intent.action)
            assertEquals(ProjectInfo.URL, intent.dataString)
        }
    }

    @Test fun `首次打开首页即可查看诊断日志 无需连接服务器`() {
        Robolectric.buildActivity(AssistActivity::class.java).setup().use { controller ->
            val activity = controller.get()
            assertTrue(activity.findViewById<Button>(R.id.btn_diagnostic_logs).performClick())
            val dialog = ShadowDialog.getLatestDialog()
            assertNotNull("日志按钮必须显示对话框", dialog)
            assertTrue(dialog.isShowing)
            assertNotNull((dialog as AlertDialog).getButton(AlertDialog.BUTTON_POSITIVE))
        }
    }
}
