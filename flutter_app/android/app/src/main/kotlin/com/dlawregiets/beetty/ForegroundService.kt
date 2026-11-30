package com.dlawregiets.beetty

import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.app.Service
import android.content.Context
import android.content.Intent
import android.content.pm.ServiceInfo
import android.os.Build
import android.os.IBinder
import android.util.Log

/**
 * Keeps the process, and so the background engine with its MQTT connections
 * (see [BeettyEngineHost]), alive while Beetty listens.
 */
class ForegroundService : Service() {
    override fun onCreate() {
        super.onCreate()
        createChannel()
    }

    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        // A null intent is Android restarting the service after killing the
        // process: the engine is starting over, not connected.
        val text = intent?.getStringExtra(EXTRA_TEXT) ?: "Reconnecting…"
        val notification = buildNotification(text)
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.UPSIDE_DOWN_CAKE) {
            startForeground(
                NOTIFICATION_ID,
                notification,
                ServiceInfo.FOREGROUND_SERVICE_TYPE_SPECIAL_USE,
            )
        } else {
            startForeground(NOTIFICATION_ID, notification)
        }
        instance = this
        // Started at boot or restarted by Android: run the engine, whose
        // Dart side reconnects. Already running: nothing happens.
        BeettyEngineHost.ensure(this)
        return START_STICKY
    }

    override fun onDestroy() {
        if (instance === this) instance = null
        super.onDestroy()
    }

    // Only time-limited service types get this; stop cleanly rather than
    // let Android crash the process if the type ever becomes one.
    override fun onTimeout(startId: Int, fgsType: Int) {
        stopSelf()
    }

    private fun show(text: String) {
        getSystemService(NotificationManager::class.java)
            .notify(NOTIFICATION_ID, buildNotification(text))
    }

    override fun onBind(intent: Intent?): IBinder? = null

    private fun buildNotification(text: String): Notification {
        val openIntent = Intent(this, MainActivity::class.java).apply {
            flags = Intent.FLAG_ACTIVITY_SINGLE_TOP or Intent.FLAG_ACTIVITY_CLEAR_TOP
        }
        val pendingIntent = PendingIntent.getActivity(
            this,
            0,
            openIntent,
            PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE,
        )
        return Notification.Builder(this, CHANNEL_ID)
            .setSmallIcon(R.drawable.ic_stat_beetty)
            .setContentTitle("Beetty")
            .setContentText(text)
            .setContentIntent(pendingIntent)
            .setOngoing(true)
            .setOnlyAlertOnce(true)
            .setShowWhen(false)
            .setCategory(Notification.CATEGORY_SERVICE)
            .build()
    }

    private fun createChannel() {
        val manager = getSystemService(NotificationManager::class.java)
        if (manager.getNotificationChannel(CHANNEL_ID) == null) {
            val channel = NotificationChannel(
                CHANNEL_ID,
                "Connection",
                NotificationManager.IMPORTANCE_LOW,
            ).apply {
                description = "Background MQTT connection status"
                setShowBadge(false)
            }
            manager.createNotificationChannel(channel)
        }
    }

    companion object {
        private const val CHANNEL_ID = "beetty_connection"
        private const val NOTIFICATION_ID = 1000
        private const val EXTRA_TEXT = "text"

        @Volatile
        private var instance: ForegroundService? = null

        /** Starts the service, or just updates its text when it runs. */
        fun start(context: Context, text: String) {
            instance?.let {
                it.show(text)
                return
            }
            val intent = Intent(context, ForegroundService::class.java)
                .putExtra(EXTRA_TEXT, text)
            try {
                if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
                    context.startForegroundService(intent)
                } else {
                    context.startService(intent)
                }
            } catch (error: Exception) {
                // Android refuses background starts in some states; the
                // app retries when it is next opened.
                Log.w("Beetty", "Could not start the foreground service", error)
            }
        }

        /** Updates the notification text; does nothing when not running. */
        fun update(text: String) {
            instance?.show(text)
        }

        fun stop(context: Context) {
            context.stopService(Intent(context, ForegroundService::class.java))
        }
    }
}
