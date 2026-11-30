package com.dlawregiets.beetty

import android.content.Context
import io.flutter.embedding.engine.FlutterEngine
import io.flutter.embedding.engine.FlutterEngineCache
import io.flutter.embedding.engine.dart.DartExecutor
import io.flutter.plugin.common.EventChannel
import io.flutter.plugin.common.MethodChannel

/**
 * Owns the one FlutterEngine of the process, so the MQTT connections in it
 * outlive the activity. The foreground service starts it (on boot, or when
 * Android restarts the service), and MainActivity attaches to it to draw the
 * UI; closing the activity leaves it running.
 */
object BeettyEngineHost {
    const val ENGINE_ID = "beetty"

    private var shareChannel: MethodChannel? = null
    private var pendingSharedText: String? = null

    @Synchronized
    fun ensure(context: Context): FlutterEngine {
        FlutterEngineCache.getInstance().get(ENGINE_ID)?.let { return it }
        val app = context.applicationContext
        // Plugins register automatically; activity-bound ones attach when
        // MainActivity does.
        val engine = FlutterEngine(app)
        register(app, engine)
        engine.dartExecutor.executeDartEntrypoint(
            DartExecutor.DartEntrypoint.createDefault(),
        )
        FlutterEngineCache.getInstance().put(ENGINE_ID, engine)
        return engine
    }

    /** Hands shared text to Dart, or keeps it until Dart asks for it. */
    fun share(text: String) {
        pendingSharedText = text
        shareChannel?.invokeMethod(
            "sharedText",
            text,
            object : MethodChannel.Result {
                override fun success(result: Any?) {
                    if (pendingSharedText == text) pendingSharedText = null
                }

                override fun error(code: String, message: String?, details: Any?) {}
                override fun notImplemented() {}
            },
        )
    }

    private fun register(app: Context, engine: FlutterEngine) {
        val messenger = engine.dartExecutor.binaryMessenger
        shareChannel = MethodChannel(messenger, "beetty/share").apply {
            setMethodCallHandler { call, result ->
                when (call.method) {
                    "getInitialSharedText" -> {
                        result.success(pendingSharedText)
                        pendingSharedText = null
                    }
                    else -> result.notImplemented()
                }
            }
        }
        // One engine per process, so one network callback.
        EventChannel(messenger, "beetty/network").setStreamHandler(NetworkWatcher(app))
        MethodChannel(messenger, "beetty/service").setMethodCallHandler { call, result ->
            when (call.method) {
                "start" -> {
                    ForegroundService.start(app, call.argument<String>("text") ?: "Connecting…")
                    result.success(null)
                }
                "update" -> {
                    ForegroundService.update(call.argument<String>("text") ?: "")
                    result.success(null)
                }
                "stop" -> {
                    ForegroundService.stop(app)
                    result.success(null)
                }
                else -> result.notImplemented()
            }
        }
    }
}
