package com.cabinet.assist

object DiagnosticText {
    private val query = Regex("(?i)([?&](?:k|token)=)[^&\\s]+")
    private val token = Regex("(?i)((?:serverToken|token)\\s*[=:]\\s*)[^\\s&,]+")
    private val authorization = Regex("(?i)(Authorization\\s*:\\s*)(?:Bearer|Basic)\\s+[^\\s]+")
    private val jsonToken = Regex("(?i)(\"(?:token|serverToken)\"\\s*:\\s*\")[^\"]+")

    fun redact(text: String): String {
        var safe = query.replace(text) { it.groupValues[1] + "[已隐藏]" }
        safe = token.replace(safe) { it.groupValues[1] + "[已隐藏]" }
        safe = authorization.replace(safe) { it.groupValues[1] + "[已隐藏]" }
        return jsonToken.replace(safe) { it.groupValues[1] + "[已隐藏]" }
    }
}
