# Flutter 用户端按结算模块优化页面布局

2026-12-31 用户要求更新 `frontend/flutter_application`，先优化页面，参考结算模块的页面和布局。

范围：用户端视觉与页面组织。登录、工作台、主体、场所、人员、品牌、关系、路径、导入、主责和设置页改为浅色侧栏、面包屑加大标题、筛选条、表格、分页和分区卡片。接口仍走现有 `/api/v1`，响应 `{ code, message, data }`，分页 `spec.Result[T]`。管理端 `frontend/web` 不复用。

对照：`/Users/whx/project/whxwfx/settlement/flutter_application` 的侧栏、`SettlementPage`、`SectionCard`、`AppFilterBar`、`AppTable`、`AppPager`。

2026-12-31 已完成页面改造：登录、工作台、主体、场所、人员、品牌、关系、路径、导入、主责和设置改为结算风格布局。`flutter analyze` 与 `flutter test` 通过。浏览器已核对登录页桌面和窄屏布局；工作台与主体列表由 widget 测试覆盖。本机 HTTP 预览无法完成 IAM SSO，登录后的真实数据页仍需在 HTTPS 站点验证。
