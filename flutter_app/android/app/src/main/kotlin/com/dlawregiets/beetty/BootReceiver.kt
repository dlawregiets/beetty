package com.dlawregiets.beetty

import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import android.util.Log

/**
 * Starts listening after a reboot: the foreground service starts the
 * background engine, which reconnects without opening any screen.
 */
class BootReceiver : BroadcastReceiver() {
    override fun onReceive(context: Context, intent: Intent) {
        if (intent.action != Intent.ACTION_BOOT_COMPLETED) return
        try {
            ForegroundService.start(context, "Connecting…")
        } catch (error: Exception) {
            // Never crash at boot; opening the app starts listening instead.
            Log.w("Beetty", "Could not start listening at boot", error)
        }
    }
}
