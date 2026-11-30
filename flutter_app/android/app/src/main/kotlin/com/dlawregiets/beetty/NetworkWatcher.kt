package com.dlawregiets.beetty

import android.content.Context
import android.net.ConnectivityManager
import android.net.Network
import android.net.NetworkCapabilities
import android.os.Handler
import android.os.Looper
import io.flutter.plugin.common.EventChannel

/**
 * Streams the default network to Dart on `beetty/network` as
 * `{online, wifi, id}`: the current state on listen, then each change.
 * Capability updates that change none of the three (signal strength, say)
 * are not sent.
 */
class NetworkWatcher(context: Context) : EventChannel.StreamHandler {
    private val connectivity =
        context.getSystemService(ConnectivityManager::class.java)
    private val main = Handler(Looper.getMainLooper())
    private var sink: EventChannel.EventSink? = null
    private var callback: ConnectivityManager.NetworkCallback? = null
    private var last: Map<String, Any?>? = null

    /** The network last reported as the default, so a late loss of an old
     *  one (after a Wi-Fi to mobile handoff) is not reported as offline. */
    private var current: Network? = null

    override fun onListen(arguments: Any?, events: EventChannel.EventSink) {
        // A second listen (Dart restarting its stream) replaces the first.
        release()
        sink = events
        last = null
        val active = connectivity.activeNetwork
        send(active, active?.let { connectivity.getNetworkCapabilities(it) })
        val cb = object : ConnectivityManager.NetworkCallback() {
            override fun onCapabilitiesChanged(
                network: Network,
                capabilities: NetworkCapabilities,
            ) = send(network, capabilities)

            override fun onLost(network: Network) {
                if (network == current) send(null, null)
            }
        }
        callback = cb
        // Callbacks arrive on the main thread, where the sink must be used.
        connectivity.registerDefaultNetworkCallback(cb, main)
    }

    override fun onCancel(arguments: Any?) = release()

    /** Unregisters the network callback; safe to call more than once. */
    fun release() {
        callback?.let {
            try {
                connectivity.unregisterNetworkCallback(it)
            } catch (_: IllegalArgumentException) {
            }
        }
        callback = null
        sink = null
    }

    private fun send(network: Network?, capabilities: NetworkCapabilities?) {
        val online = network != null && capabilities != null &&
            capabilities.hasCapability(NetworkCapabilities.NET_CAPABILITY_INTERNET)
        val wifi = online && (
            capabilities!!.hasTransport(NetworkCapabilities.TRANSPORT_WIFI) ||
                capabilities.hasTransport(NetworkCapabilities.TRANSPORT_ETHERNET)
            )
        val status = mapOf(
            "online" to online,
            "wifi" to wifi,
            "id" to if (online) network.toString() else null,
        )
        current = if (online) network else null
        if (status == last) return
        last = status
        sink?.success(status)
    }
}
