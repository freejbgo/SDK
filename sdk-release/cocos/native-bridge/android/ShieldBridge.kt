package com.yourcompany.yourgame // TODO: 改成与 Cocos Android 工程 applicationId 一致

import mobile.Shield

/**
 * Cocos 原生桥：在进服前调用 [start]，成功后将 [localPort] 回传脚本。
 * 勿在本类或资源中写入源站地址。
 */
object ShieldBridge {
    private val shield = Shield()

    @JvmStatic
    fun start(instanceId: String, key: String): Int {
        return shield.init(instanceId, key).toInt()
    }

    @JvmStatic
    fun localPort(ruleIndex: Int): Int {
        return shield.localPort(ruleIndex.toLong()).toInt()
    }

    @JvmStatic
    fun clinkStart(key: String): Int {
        return shield.clinkInit(key).toInt()
    }
}