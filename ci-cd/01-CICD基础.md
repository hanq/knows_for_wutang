# CI/CD 持续集成与持续部署

## 核心理念

> **CI**：频繁地把代码变更合并到主干，每次合并自动构建+测试。
> **CD**：通过 CI 验证的变更自动部署到目标环境。

## 关键术语

| 术语 | 说明 |
|------|------|
| Pipeline | 从代码提交→构建→测试→部署的自动化流水 |
| Stage | 流水线中的阶段（Build → Test → Deploy）|
| Job / Step | 阶段内的具体任务 |
| Artifact | 构建产物（jar、docker image、dist 包）|
| Runner / Agent | 执行 CI 任务的节点 |

## 常见平台对比

| 平台 | 托管 | 配置方式 | 特点 |
|------|------|----------|------|
| GitHub Actions | 云端 | `.github/workflows/*.yml` | 生态丰富、marketplace |
| GitLab CI | 自托管/云端 | `.gitlab-ci.yml` | 与 GitLab 深度集成 |
| Jenkins | 自托管 | Jenkinsfile / UI | 灵活但维护重 |
| Azure DevOps | 云端 | YAML / Classic | 微软生态 |

## GitHub Actions 示例

```yaml
name: CI
on: [push, pull_request]
jobs:
  build:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - run: npm ci
      - run: npm test
```

## 笔记
（在此记录学习和实践中的理解）
