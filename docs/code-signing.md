# Code signing

## Status

Windows release binaries are currently **unsigned**, so SmartScreen may warn on first run
("More info → Run anyway"). The release workflow already contains two optional signing paths;
both are skipped until configured:

1. **SignPath Foundation** (preferred) — free code signing for open source projects.
   The certificate is issued to the *project* (not a person), the private key lives on
   SignPath's HSM, and SignPath verifies that the binary was built from this repository
   by GitHub Actions. No PFX, no USB token, no cost.
2. **Own PFX certificate** — classic `signtool` path via `WINDOWS_CERT_PFX` /
   `WINDOWS_CERT_PASSWORD` secrets (used only when SignPath is not configured).

## SignPath Foundation: how to apply

1. Go to <https://signpath.org/apply> and submit the project:
   - Repository: `https://github.com/xuejike/openditto`
   - License: MIT (OSI-approved)
   - Describe the project and its release process (tag-triggered GitHub Actions release).
2. Approval is a manual review by the foundation (can take days to weeks).
   Requirements: public repo, OSI license, active project, builds on GitHub-hosted runners
   (openDitto already satisfies all of these).
3. Once approved you get a SignPath.io organization with a project and a code signing
   certificate for openDitto.

## After approval: enable signing in CI

Checklist (repository admin):

1. Install the [SignPath GitHub App](https://github.com/apps/signpath) and grant it access
   to `xuejike/openditto` (needed for origin/audit verification).
2. In SignPath.io, create an **artifact configuration** matching the uploaded ZIP
   (`unsigned-windows`, containing the three PE files at the zip root):

   ```xml
   <artifact-configuration xmlns="http://signpath.io/artifact-configuration/v1">
     <zip-file>
       <pe-file path="openDitto.exe">
         <authenticode-sign/>
       </pe-file>
       <pe-file path="Sqlitecore.dll">
         <authenticode-sign/>
       </pe-file>
       <pe-file path="openditto-setup-*.exe">
         <authenticode-sign/>
       </pe-file>
     </zip-file>
   </artifact-configuration>
   ```

3. Create a **signing policy** for releases (e.g. `release-signing`) that uses this
   artifact configuration and auto-approves requests from the trusted GitHub build system.
4. Create an **API token** for a user with submitter permission on that project/policy.
5. In the GitHub repository settings, add:
   - Secret: `SIGNPATH_API_TOKEN`
   - Variables: `SIGNPATH_ORGANIZATION_ID`, `SIGNPATH_PROJECT_SLUG`, `SIGNPATH_SIGNING_POLICY_SLUG`
6. Push the next `v*` tag. The workflow uploads the unsigned artifact, submits the signing
   request, waits for completion, and publishes the **signed** installer and portable zip.

Notes:

- SignPath requires all jobs to run on GitHub-hosted runners (we use `windows-latest`).
- The artifact must be uploaded with `actions/upload-artifact` v4+ before submission —
  already wired in `.github/workflows/release.yml`.
- Keep the file names inside the ZIP unchanged; the signed artifact is extracted back over
  `build/windows-amd64/` before packaging.

---

# 代码签名（中文）

## 现状

Windows 发布二进制**暂未签名**，首次运行 SmartScreen 可能提示（"更多信息 → 仍要运行"）。
Release 工作流已内置两条可选签名路线，未配置时自动跳过：

1. **SignPath Foundation**（首选）——面向开源项目的免费代码签名。证书签发给*项目*而非个人，
   私钥保存在 SignPath 的 HSM 上，由 SignPath 验证二进制确实来自本仓库的 GitHub Actions 构建。
   无需 PFX、无需 USB token、零成本。
2. **自有 PFX 证书**——传统 `signtool` 路线，配置 `WINDOWS_CERT_PFX` / `WINDOWS_CERT_PASSWORD`
   secrets 即可（仅在未配置 SignPath 时生效）。

## 申请步骤

1. 打开 <https://signpath.org/apply> 提交项目：
   - 仓库：`https://github.com/xuejike/openditto`
   - 许可证：MIT（OSI 认证）
   - 说明项目与发布流程（tag 触发的 GitHub Actions 自动发布）。
2. 基金会人工审核（数天到数周）。要求：公开仓库、OSI 许可证、活跃项目、
   GitHub 托管 runner 构建——openDitto 全部满足。
3. 通过后获得 SignPath.io 组织、项目与 openDitto 的代码签名证书。

## 通过后启用 CI 签名

1. 安装 [SignPath GitHub App](https://github.com/apps/signpath) 并授权访问本仓库。
2. 在 SignPath.io 创建 **artifact configuration**（对应上传的 ZIP，根目录三个 PE 文件），
   XML 示例见上方英文部分。
3. 创建发布用 **signing policy**（如 `release-signing`），绑定该 artifact configuration，
   对来自可信 GitHub 构建系统的请求自动批准。
4. 为具有提交权限的用户创建 **API token**。
5. 在 GitHub 仓库设置中添加：
   - Secret：`SIGNPATH_API_TOKEN`
   - 变量：`SIGNPATH_ORGANIZATION_ID`、`SIGNPATH_PROJECT_SLUG`、`SIGNPATH_SIGNING_POLICY_SLUG`
6. 推送下一个 `v*` tag：工作流自动上传未签名产物 → 提交签名请求 → 等待完成 →
   发布**已签名**的安装包与便携 zip。

注意：SignPath 要求全部 job 运行在 GitHub 托管 runner（已满足）；产物必须先用
`actions/upload-artifact` v4+ 上传（工作流已接好）；ZIP 内文件名保持不变，
签名后的文件会覆盖回 `build/windows-amd64/` 再打包。