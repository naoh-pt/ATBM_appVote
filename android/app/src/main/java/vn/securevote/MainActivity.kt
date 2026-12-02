package vn.securevote

import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawingPadding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Card
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.material3.lightColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.unit.dp
import java.io.IOException
import kotlinx.coroutines.async
import kotlinx.coroutines.coroutineScope
import org.json.JSONException

private val colors = lightColorScheme(
    primary = Color(0xFF235C49),
    background = Color(0xFFF5F8F4),
    surface = Color(0xFFFFFFFF),
    surfaceVariant = Color(0xFFE7EFE8),
)

private sealed interface DemoState {
    data object Unconfigured : DemoState
    data object Loading : DemoState
    data object Failed : DemoState
    data class Connected(val election: Election) : DemoState
}

class MainActivity : ComponentActivity() {
    private val issuer = BuildConfig.ISSUER_URL.takeIf(String::isNotEmpty)?.let(::ElectionClient)
    private val ballot = BuildConfig.BALLOT_URL.takeIf(String::isNotEmpty)?.let(::ElectionClient)

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        enableEdgeToEdge()
        setContent {
            MaterialTheme(colorScheme = colors) {
                Surface(modifier = Modifier.fillMaxSize(), color = MaterialTheme.colorScheme.background) {
                    DemoScreen(issuer, ballot)
                }
            }
        }
    }
}

@Composable
private fun DemoScreen(issuer: ElectionClient?, ballot: ElectionClient?) {
    var retry by remember { mutableIntStateOf(0) }
    var state by remember { mutableStateOf<DemoState>(DemoState.Loading) }

    LaunchedEffect(retry, issuer, ballot) {
        if (issuer == null || ballot == null) {
            state = DemoState.Unconfigured
            return@LaunchedEffect
        }
        state = DemoState.Loading
        state = try {
            coroutineScope {
                val issuerElection = async { issuer.readDemo() }
                val ballotElection = async { ballot.readDemo() }
                val election = issuerElection.await()
                if (election == ballotElection.await()) DemoState.Connected(election) else DemoState.Failed
            }
        } catch (_: IOException) {
            DemoState.Failed
        } catch (_: JSONException) {
            DemoState.Failed
        }
    }

    Column(
        modifier = Modifier.safeDrawingPadding().verticalScroll(rememberScrollState()).padding(24.dp),
        verticalArrangement = Arrangement.spacedBy(16.dp),
    ) {
        Text("Secure Vote", style = MaterialTheme.typography.headlineLarge)
        when (val current = state) {
            DemoState.Unconfigured -> Text("Bản dựng chưa có địa chỉ dịch vụ.")
            DemoState.Loading -> Text("Đang kết nối với dịch vụ cấp quyền và hòm phiếu…")
            DemoState.Failed -> Text("Không thể đọc cùng cấu hình cuộc bầu chọn qua hai dịch vụ.")
            is DemoState.Connected -> {
                Card(modifier = Modifier.fillMaxWidth()) {
                    Column(
                        modifier = Modifier.padding(20.dp),
                        verticalArrangement = Arrangement.spacedBy(8.dp),
                    ) {
                        Text(current.election.title, style = MaterialTheme.typography.titleLarge)
                        if (current.election.status == "DRAFT") Text("Bản nháp")
                        current.election.candidates.forEach { Text(it.name) }
                    }
                }
                Text("Cấp quyền và hòm phiếu đã kết nối qua HTTPS.")
            }
        }
        if (state != DemoState.Unconfigured) {
            OutlinedButton(onClick = { retry++ }, enabled = state != DemoState.Loading) {
                Text("Kiểm tra lại")
            }
        }
    }
}
