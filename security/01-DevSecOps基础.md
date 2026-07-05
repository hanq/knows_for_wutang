# DevSecOps 安全

## 安全左移 (Shift Left)

> 把安全性验证从上线前移到开发的每个阶段——设计、编码、构建、测试。

## 关键实践

| 阶段 | 实践 | 工具 |
|------|------|------|
| 代码 | 静态扫描 (SAST) | SonarQube, Semgrep |
| 依赖 | 开源组件扫描 (SCA) | Snyk, Trivy, Dependabot |
| 镜像 | 镜像脆弱性扫描 | Trivy, Clair |
| 运行时 | 动态安全测试 (DAST) | OWASP ZAP, Burp |
| 密钥 | 密钥管理 | HashiCorp Vault, AWS Secrets Manager |

## 笔记
（在此记录学习和实践中的理解）
