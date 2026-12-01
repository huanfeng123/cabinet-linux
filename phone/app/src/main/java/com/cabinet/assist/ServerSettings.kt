package com.cabinet.assist

/** 服务端实际生效值；零上限表示兼容未提供预算提示的旧服务端。 */
data class ServerSettings(
    val depth: Int = 0,
    val hashMB: Int = 0,
    val threads: Int = 0,
    val multiPV: Int = 0,
    val moveTimeMS: Int? = null,
    val maxHashMB: Int = 0,
    val maxThreads: Int = 0,
) {
    fun hashChoices(): IntArray {
        val values = intArrayOf(32, 64, 128, 256, 512, 1024, 2048, 3072, 4096, 6144, 8192, 10240)
        return if (maxHashMB > 0) values.filter { it <= maxHashMB }.toIntArray() else values
    }
}

fun compactHashLabel(mb: Int): String =
    if (mb >= 1024 && mb % 1024 == 0) "${mb / 1024}G" else "${mb}M"
