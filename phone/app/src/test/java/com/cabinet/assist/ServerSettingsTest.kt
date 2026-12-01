package com.cabinet.assist

import org.junit.Assert.*
import org.junit.Test

class ServerSettingsTest {
    @Test fun `小内存档使用清楚而紧凑的单位`() {
        assertEquals("128M", compactHashLabel(128))
        assertEquals("256M", compactHashLabel(256))
        assertEquals("1G", compactHashLabel(1024))
    }
    @Test fun `手机只提供服务器预算内的 Hash 档位`() {
        val settings = ServerSettings(maxHashMB = 256)
        assertArrayEquals(intArrayOf(32, 64, 128, 256), settings.hashChoices())
        assertFalse(settings.hashChoices().contains(512))
    }
    @Test fun `没有预算提示时兼容旧服务端`() {
        assertTrue(ServerSettings().hashChoices().contains(10240))
    }
    @Test fun `分享和上报日志隐藏连接凭据`() {
        val text = DiagnosticText.redact("cabinet://connect?u=wss://host/ws&k=secret123&f=abc token=private Authorization: Bearer abcdef")
        assertFalse(text.contains("secret123"))
        assertFalse(text.contains("private"))
        assertFalse(text.contains("abcdef"))
        assertTrue(text.contains("wss://host/ws"))
    }
    @Test fun `项目介绍包含自建服务端和正确项目链接`() {
        assertEquals("https://github.com/huanfeng123/cabinet-linux", ProjectInfo.URL)
        assertTrue(ProjectInfo.DESCRIPTION.contains("Linux"))
        assertTrue(ProjectInfo.DESCRIPTION.contains("扫码"))
    }
}
