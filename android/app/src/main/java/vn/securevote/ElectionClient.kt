package vn.securevote

import java.io.IOException
import java.util.concurrent.TimeUnit
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import okhttp3.Authenticator
import okhttp3.CookieJar
import okhttp3.HttpUrl
import okhttp3.HttpUrl.Companion.toHttpUrl
import okhttp3.OkHttpClient
import okhttp3.Request
import org.json.JSONObject

internal data class Candidate(val id: String, val name: String)

internal data class Election(
    val id: String,
    val title: String,
    val status: String,
    val opensAt: String,
    val closesAt: String,
    val candidates: List<Candidate>,
)

internal class ElectionClient(baseUrl: String) {
    private val base: HttpUrl = baseUrl.toHttpUrl().also {
        require(it.isHttps && it.username.isEmpty() && it.password.isEmpty())
    }
    private val http = OkHttpClient.Builder()
        .cookieJar(CookieJar.NO_COOKIES)
        .authenticator(Authenticator.NONE)
        .proxyAuthenticator(Authenticator.NONE)
        .followRedirects(false)
        .followSslRedirects(false)
        .callTimeout(5, TimeUnit.SECONDS)
        .build()

    suspend fun readDemo(): Election = withContext(Dispatchers.IO) {
        val url = base.newBuilder()
            .addPathSegments("public/elections/demo-2026")
            .build()
        val request = Request.Builder().url(url).header("Accept", "application/json").build()
        http.newCall(request).execute().use { response ->
            if (!response.isSuccessful) throw IOException("Election unavailable")
            val payload = response.peekBody(16_385).bytes()
            if (payload.size > 16_384) throw IOException("Election response is too large")
            val body = JSONObject(payload.toString(Charsets.UTF_8))
            val candidates = body.getJSONArray("candidates")
            Election(
                id = body.getString("id"),
                title = body.getString("title"),
                status = body.getString("status"),
                opensAt = body.getString("opensAt"),
                closesAt = body.getString("closesAt"),
                candidates = List(candidates.length()) {
                    val candidate = candidates.getJSONObject(it)
                    Candidate(candidate.getString("id"), candidate.getString("name"))
                },
            )
        }
    }
}
