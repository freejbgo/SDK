package com.shield.clink

import io.flutter.embedding.engine.plugins.FlutterPlugin
import io.flutter.plugin.common.MethodCall
import io.flutter.plugin.common.MethodChannel

import mobile.Shield

/** Expects [shield-mobile.aar] on the host app classpath (gomobile bind output). */
class ShieldClinkPlugin : FlutterPlugin, MethodChannel.MethodCallHandler {
    private lateinit var channel: MethodChannel
    private val shield = Shield()

    override fun onAttachedToEngine(binding: FlutterPlugin.FlutterPluginBinding) {
        channel = MethodChannel(binding.binaryMessenger, "com.shield/clink")
        channel.setMethodCallHandler(this)
    }

    override fun onDetachedFromEngine(binding: FlutterPlugin.FlutterPluginBinding) {
        channel.setMethodCallHandler(null)
    }

    override fun onMethodCall(call: MethodCall, result: MethodChannel.Result) {
        when (call.method) {
            "clinkStart" -> {
                val key = call.argument<String>("key")
                if (key.isNullOrBlank()) {
                    result.success(170)
                    return
                }
                val instanceId = call.argument<String>("instanceId")
                val code = if (!instanceId.isNullOrBlank()) {
                    shield.init(instanceId, key)
                } else {
                    shield.clinkInit(key)
                }
                result.success(code)
            }
            "clinkStop" -> result.success(shield.stop())
            "dunGetRunState" -> result.success(shield.state())
            "dunGetCurrentTCPPort" -> {
                val ip = call.argument<String>("ip") ?: "127.0.0.1"
                val port = call.argument<Int>("port") ?: 0
                result.success(shield.resolveListenPort(ip, port))
            }
            "localPort" -> {
                val index = call.argument<Int>("index") ?: 0
                result.success(shield.localPort(index))
            }
            else -> result.notImplemented()
        }
    }
}
