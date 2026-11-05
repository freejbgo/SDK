package com.shield.demo

import android.os.Bundle
import android.widget.Button
import android.widget.TextView
import androidx.appcompat.app.AppCompatActivity
import com.google.android.material.textfield.TextInputEditText
import mobile.Shield
import java.io.BufferedReader
import java.io.InputStreamReader
import java.net.InetSocketAddress
import java.security.SecureRandom
import java.security.cert.X509Certificate
import java.util.concurrent.Executors
import java.util.concurrent.Future
import java.util.concurrent.TimeUnit
import java.util.concurrent.atomic.AtomicBoolean
import javax.net.ssl.SSLContext
import javax.net.ssl.SSLSocket
import javax.net.ssl.TrustManager
import javax.net.ssl.X509TrustManager

class MainActivity : AppCompatActivity() {
    private val shield = Shield()
    private val worker = Executors.newSingleThreadExecutor()
    private val pingRunning = AtomicBoolean(false)
    private var pingFuture: Future<*>? = null

    private lateinit var instanceInput: TextInputEditText
    private lateinit var keyInput: TextInputEditText
    private lateinit var codeText: TextView
    private lateinit var logText: TextView

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        setContentView(R.layout.activity_main)

        instanceInput = findViewById(R.id.instanceInput)
        keyInput = findViewById(R.id.keyInput)
        codeText = findViewById(R.id.codeText)
        logText = findViewById(R.id.logText)

        findViewById<Button>(R.id.initButton).setOnClickListener {
            startInit()
        }
    }

    private fun startInit() {
        findViewById<Button>(R.id.initButton).isEnabled = false
        stopPing()

        val instance = instanceInput.text?.toString()?.trim().orEmpty()
        val key = keyInput.text?.toString().orEmpty()

        worker.execute {
            val code = shield.init(instance, key)
            runOnUiThread {
                codeText.text = getString(R.string.code_label, code)
                findViewById<Button>(R.id.initButton).isEnabled = true
            }
            if (code == 150) {
                val port = shield.localPort(0)
                if (port > 0) {
                    startPing(port)
                } else {
                    appendLog("LocalPort(0) unavailable.")
                }
            }
        }
    }

    private fun startPing(port: Int) {
        pingRunning.set(true)
        pingFuture = worker.submit {
            val ssl = trustAllSslContext()
            while (pingRunning.get()) {
                try {
                    val socket = ssl.socketFactory.createSocket() as SSLSocket
                    socket.use { s ->
                        s.connect(InetSocketAddress("127.0.0.1", port), 5000)
                        s.startHandshake()
                        s.outputStream.write("ping\n".toByteArray(Charsets.UTF_8))
                        val line = BufferedReader(InputStreamReader(s.inputStream)).readLine()
                        if (line != null) {
                            appendLog(line.trim())
                        }
                    }
                } catch (ex: Exception) {
                    appendLog(ex.message ?: ex.toString())
                }
                try {
                    Thread.sleep(1000)
                } catch (_: InterruptedException) {
                    break
                }
            }
        }
    }

    private fun stopPing() {
        pingRunning.set(false)
        pingFuture?.cancel(true)
        pingFuture = null
    }

    private fun appendLog(line: String) {
        runOnUiThread {
            logText.append(line + "\n")
        }
    }

    private fun trustAllSslContext(): SSLContext {
        val trustAll = arrayOf<TrustManager>(
            object : X509TrustManager {
                override fun checkClientTrusted(chain: Array<out X509Certificate>?, authType: String?) {}
                override fun checkServerTrusted(chain: Array<out X509Certificate>?, authType: String?) {}
                override fun getAcceptedIssuers(): Array<X509Certificate> = emptyArray()
            },
        )
        return SSLContext.getInstance("TLS").apply {
            init(null, trustAll, SecureRandom())
        }
    }

    override fun onDestroy() {
        stopPing()
        worker.execute { shield.stop() }
        worker.shutdown()
        worker.awaitTermination(2, TimeUnit.SECONDS)
        super.onDestroy()
    }
}
