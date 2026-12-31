# HXCRM 用户端

使用新版 IAM 应用会话。服务端准备见 [CRM 应用登记](../../docs/controller/crm.md)。登录后在设置中选择默认组织，服务端仍按当前 IAM 策略限制实际可见范围。页面采用浅色侧栏、面包屑加大标题、筛选条、表格和分区卡片。

## Flutter Web

运行 `flutter build web`，把产物部署在 CRM 的 HTTPS 站点根路径，代理同源 `/api/` 到 CRM。使用后端机密客户端登录，回调必须指向该站点的 `/api/v1/sso/callback`。浏览器只通过 HttpOnly Cookie 建立会话。

## 原生客户端

在 IAM 单独登记非机密客户端。桌面端 kind 为 desktop，移动端为 mobile。回调精确填写 `http://127.0.0.1:43871/callback`。登录期间使用系统浏览器和临时回环监听，验证 state 后向 IAM 兑换一次性票据。IAM 登录站点需要同时代理 IAM 的 `/api/v1/sso/`。

```sh
flutter pub get
flutter run --dart-define=API_BASE=https://crm.example \
  --dart-define=IAM_LOGIN_URL=https://identity.example \
  --dart-define=IAM_APPLICATION=crm --dart-define=IAM_CLIENT_ID=c_example
flutter analyze
flutter test
```

只在内存中保存应用令牌。进程重启后需重新进入统一登录。不要向客户端打包 IAM 服务密钥或机密 Web 客户端密钥。
