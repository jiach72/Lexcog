# xlsx-0.20.2 tarball — 供应链说明

此目录包含通过 `file:./packages/xlsx-0.20.2.tgz` 形式引入的 `xlsx` 依赖，用于 Office 文档（Excel / CSV / ODS）的读写。

## 基本信息

| 项目 | 值 |
|---|---|
| 包名 | `xlsx` |
| 版本 | 0.20.2 |
| 上游维护方 | SheetJS（https://sheetjs.com）|
| 源代码仓库 | https://git.sheetjs.com/SheetJS/sheetjs |
| 许可证 | Apache-2.0 |
| 文件路径 | `./xlsx-0.20.2.tgz` |
| 文件大小 | 2,393,376 bytes |
| SHA256 | `14E0F4CF262C222F61A426864D192B71733A2AF4A2B5C2C42D1E45317F246F7C` |
| 仓库引用 | `"xlsx": "file:./packages/xlsx-0.20.2.tgz"`（`frontend/package.json`）|

## 固定目的

避免 npm registry 中 `xlsx` 包的版本漂移或潜在的维护更替导致构建不一致。
此版本对应 upstream tag `v0.20.2`，已在 `frontend/package.json` 中硬锁定。

## 供应链验证说明

- 当前网络环境无法访问 npm registry，因此无法通过 `npm view xlsx@0.20.2 dist` 获取 registry 侧的 integrity hash 做交叉验证。
- 上游仓库未提供官方的 npm integrity 校验和（`integrity` 字段仅在 registry 元数据中）。
- 此 tarball 已通过以下方式验证：
  1. 包内 `package.json` 确认 `name`、`version`、`license`、维护方信息。
  2. 本地 SHA256 已固定（见上表）。
  3. `npm ls xlsx` 在依赖树中可解析到此本地文件。

## 验证命令

```powershell
Get-FileHash -Algorithm SHA256 frontend/packages/xlsx-0.20.2.tgz
tar -xzf frontend/packages/xlsx-0.20.2.tgz -O package/package.json
npm ls xlsx --depth=0
```

## 许可证合规

`xlsx` 采用 **Apache-2.0** 许可证，属于宽松式许可证，可合入闭源项目。
若需要在公共发行版中包含此包，应在 `third-party-notices` 中注明 SheetJS 的版权声明。

## 后续维护

如需升级 `xlsx`：
1. 下载官方 releases 中的 tarball。
2. 替换此文件。
3. 更新 `frontend/package.json` 中的 `file:` 路径。
4. 运行 `npm install` 和 `npm run build` 确认无回归。
5. 同步更新此 README 的版本和校验和。