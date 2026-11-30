package com.dlawregiets.beetty

import android.content.Context
import android.content.Intent
import io.flutter.embedding.android.FlutterActivity
import io.flutter.embedding.engine.FlutterEngine

/**
 * Draws the UI of the process-wide engine (see [BeettyEngineHost]). The engine
 * and its MQTT connections are not destroyed with the activity.
 */
class MainActivity : FlutterActivity() {
    override fun onCreate(savedInstanceState: android.os.Bundle?) {
        extractSharedText(intent)?.let(BeettyEngineHost::share)
        super.onCreate(savedInstanceState)
    }

    override fun provideFlutterEngine(context: Context): FlutterEngine =
        BeettyEngineHost.ensure(context)

    override fun shouldDestroyEngineWithHost(): Boolean = false

    override fun onNewIntent(intent: Intent) {
        super.onNewIntent(intent)
        setIntent(intent)
        extractSharedText(intent)?.let(BeettyEngineHost::share)
    }

    private fun extractSharedText(intent: Intent?): String? {
        if (intent?.action != Intent.ACTION_SEND) return null
        return (intent.getCharSequenceExtra(Intent.EXTRA_TEXT)
            ?: intent.getStringExtra(Intent.EXTRA_TEXT))
            ?.toString()
            ?.trim()
            ?.takeIf { it.isNotEmpty() }
    }
}
