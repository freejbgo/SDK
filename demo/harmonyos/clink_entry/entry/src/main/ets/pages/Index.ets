import shieldTunnel from 'libshieldtunnel.so';
import { hilog } from '@kit.PerformanceAnalysisKit';

const DOMAIN = 0x5368;
const CODE_OK = 150;

@Entry
@Component
struct Index {
  @State keyText: string = '';
  @State lastCode: number = -1;
  @State localPort: number = 0;
  @State status: string = '';

  build() {
    Column({ space: 12 }) {
      Text($r('app.string.loopback'))
        .fontSize(14)
        .fontColor('#666666')

      TextInput({ placeholder: $r('app.string.hint_key') })
        .width('92%')
        .onChange((v: string) => {
          this.keyText = v;
        })

      Button($r('app.string.btn_bind'))
        .width('60%')
        .onClick(() => {
          const code: number = shieldTunnel.clinkInit(this.keyText) as number;
          this.lastCode = code;
          if (code === CODE_OK) {
            this.localPort = shieldTunnel.localPort() as number;
            this.status = `127.0.0.1:${this.localPort}`;
            hilog.info(DOMAIN, 'ShieldClink', 'clinkInit 150 port=%{public}d', this.localPort);
          } else {
            this.localPort = 0;
            this.status = `code ${code} (see docs/sdk-integration-guide.md)`;
            hilog.warn(DOMAIN, 'ShieldClink', 'clinkInit %{public}d', code);
          }
        })

      if (this.lastCode >= 0) {
        Text(`return: ${this.lastCode}`)
        Text(this.status)
          .fontWeight(FontWeight.Medium)
      }
    }
    .height('100%')
    .width('100%')
    .justifyContent(FlexAlign.Center)
  }
}
