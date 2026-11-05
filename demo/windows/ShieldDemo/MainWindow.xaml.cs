using System.Net.Security;
using System.Net.Sockets;
using System.Text;
using System.Windows;

namespace ShieldDemo;

public partial class MainWindow : Window
{
    private CancellationTokenSource? _pingCancel;

    public MainWindow()
    {
        InitializeComponent();
        InstanceBox.Text = "550e8400-e29b-41d4-a716-446655440000";
    }

    private async void StartButton_Click(object sender, RoutedEventArgs e)
    {
        StartButton.IsEnabled = false;
        _pingCancel?.Cancel();
        _pingCancel = new CancellationTokenSource();
        var token = _pingCancel.Token;

        var instance = InstanceBox.Text.Trim();
        var key = KeyBox.Text;

        try
        {
            var code = await Task.Run(() => ShieldNative.Shield_Init(instance, key));
            CodeBlock.Text = $"Code: {code}";
            if (code != 150)
            {
                return;
            }

            var port = ShieldNative.Shield_LocalPort(0);
            if (port <= 0)
            {
                AppendLog("LocalPort(0) unavailable.");
                return;
            }

            _ = Task.Run(() => PingLoop(port, token), token);
        }
        finally
        {
            StartButton.IsEnabled = true;
        }
    }

    private async Task PingLoop(int port, CancellationToken token)
    {
        while (!token.IsCancellationRequested)
        {
            try
            {
                using var tcp = new TcpClient();
                await tcp.ConnectAsync("127.0.0.1", port, token);
                using var ssl = new SslStream(tcp.GetStream(), false, (_, _, _, _) => true);
                await ssl.AuthenticateAsClientAsync(new SslClientAuthenticationOptions
                {
                    TargetHost = "shield.local",
                    EnabledSslProtocols = System.Security.Authentication.SslProtocols.Tls12 |
                                          System.Security.Authentication.SslProtocols.Tls13,
                }, token);

                var ping = Encoding.UTF8.GetBytes("ping\n");
                await ssl.WriteAsync(ping, token);
                var buf = new byte[64];
                var n = await ssl.ReadAsync(buf.AsMemory(0, buf.Length), token);
                var line = Encoding.UTF8.GetString(buf, 0, n);
                AppendLog(line.TrimEnd());
            }
            catch (OperationCanceledException)
            {
                break;
            }
            catch (Exception ex)
            {
                AppendLog(ex.Message);
            }

            try
            {
                await Task.Delay(TimeSpan.FromSeconds(1), token);
            }
            catch (OperationCanceledException)
            {
                break;
            }
        }
    }

    private void AppendLog(string line)
    {
        Dispatcher.Invoke(() =>
        {
            LogBox.AppendText(line + Environment.NewLine);
            LogBox.ScrollToEnd();
        });
    }

    protected override void OnClosed(EventArgs e)
    {
        _pingCancel?.Cancel();
        _ = ShieldNative.Shield_Stop();
        base.OnClosed(e);
    }
}
