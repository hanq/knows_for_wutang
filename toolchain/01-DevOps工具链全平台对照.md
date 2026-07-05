# DevOps 工具链全平台对照

> DevOps 不只是 CI/CD，而是一整套覆盖"计划→编码→构建→测试→发布→部署→运营→监控"的生命周期工具链。
> 下面按功能维度，列出每个环节在各大平台和自建方案中的对应关系。

## 一、完整 DevOps 生命周期

```
Plan ─→ Code ─→ Build ─→ Test ─→ Release ─→ Deploy ─→ Operate ─→ Monitor
  ↑                                                                      │
  └──────────────────────── Feedback ────────────────────────────────────┘
```

每个环节需要的组件如下表。

## 二、全平台工具链对照表

### 1. 项目规划与协作 (Plan)

| 功能 | Azure DevOps | AWS | 阿里云 | 腾讯云 | 自建 / 开源 |
|------|-------------|-----|--------|--------|------------|
| 看板/Backlog | Boards | (无原生, 对接 Jira) | 云效 Projects | CODING 项目协同 | Jira, Redmine, OpenProject |
| 敏捷迭代 | Boards Sprint | (无) | 云效迭代 | CODING 迭代 | Jira + Scrum/Kanban |
| Wiki/文档 | Azure Wiki | (无) | 云效文档 | CODING Wiki | Confluence, GitLab Wiki, MkDocs |
| 代码审查 | Repos PR | CodeCommit PR | 云效 Codeup | CODING MR | GitLab MR, Gerrit, Gitea |
| 测试用例管理 | Test Plans | (无) | (无原生) | (无原生) | TestRail, Xray, Zephyr |

### 2. 代码与版本管理 (Code)

| 功能 | Azure DevOps | AWS | 阿里云 | 腾讯云 | 自建 / 开源 |
|------|-------------|-----|--------|--------|------------|
| Git 仓库 | Repos | CodeCommit | Codeup | CODING 仓库 | GitLab, Gitea, GitHub (SaaS) |
| Git LFS 支持 | Repos | (无) | Codeup 支持 | CODING 支持 | GitLab, GitHub, Gitea |
| 代码搜索 | Repos Code Search | CodeGuru | (无) | (无) | Sourcegraph, OpenGrok |
| Web IDE | (无原生) | Cloud9 | 云效 WebIDE | CODING WebIDE | GitLab Web IDE, VS Code Server |

### 3. CI/CD 流水线 (Build / Test / Deploy)

| 功能 | Azure DevOps | AWS | 阿里云 | 腾讯云 | 自建 / 开源 |
|------|-------------|-----|--------|--------|------------|
| CI/CD 引擎 | Pipelines | CodePipeline + CodeBuild | 云效流水线 | CODING CI | Jenkins, GitLab CI, Drone, Argo Workflows |
| 构建 Agent | Microsoft 托管 / 自托管 | CodeBuild | 云效构建机 | CODING 构建节点 | Jenkins Agent, Buildkite |
| 发布审批 | Pipelines Approvals | CodePipeline Approval | 云效人工卡点 | CODING 审批 | Jenkins + Plugin, GitLab Deploy Gate |
| 环境管理 | Pipelines Environments | CodePipeline Stages | 云效环境 | CODING 环境 | Kubernetes Namespace + ArgoCD |

### 4. 制品与镜像管理 (Package / Artifact)

| 功能 | Azure DevOps | AWS | 阿里云 | 腾讯云 | 自建 / 开源 |
|------|-------------|-----|--------|--------|------------|
| Docker 镜像仓库 | (用 ACR) | ECR | ACR | TCR | Harbor, Docker Registry |
| Maven/NuGet/npm | Artifacts | CodeArtifact | 云效 Packages | CODING 制品库 | Sonatype Nexus, JFrog Artifactory |
| Helm Chart 仓库 | (用 ACR) | ECR | ACR | TCR | Harbor, ChartMuseum |
| OCI 制品 | (用 ACR) | ECR | ACR | TCR | Harbor, Zot |

### 5. 基础设施即代码 (IaC)

| 功能 | Azure DevOps | AWS | 阿里云 | 腾讯云 | 自建 / 开源 |
|------|-------------|-----|--------|--------|------------|
| IaC 模板语言 | ARM / Bicep | CloudFormation / CDK | ROS / Terraform | TIC / Terraform | Terraform, Pulumi, OpenTofu |
| IaC 审批与部署 | Pipelines + ARM | CFN StackSets | ROS Stack | TIC 审批 | Terraform Cloud, Atlantis |
| 配置管理 | (无原生) | SSM + OpsWorks | 运维编排 OOS | 蓝鲸 CMDB | Ansible, Puppet, SaltStack |
| 密钥管理 | Key Vault | Secrets Manager | KMS | SSM 凭据 | HashiCorp Vault, SOPS |

### 6. 容器与编排

| 功能 | Azure DevOps | AWS | 阿里云 | 腾讯云 | 自建 / 开源 |
|------|-------------|-----|--------|--------|------------|
| 托管 K8s | AKS | EKS | ACK | TKE | kubeadm, Rancher, K3s |
| Serverless | Container Instances | Fargate | ECI | EKS Serverless | Knative, OpenWhisk |
| 应用打包 | (Helm / Kustomize) | (Helm / CDK8s) | Helm | Helm | Helm, Kustomize, Skaffold |
| GitOps 部署 | (ArgoCD 集成) | (Flux/Argo 集成) | (ArgoCD 集成) | (ArgoCD 集成) | ArgoCD, Flux CD, Fleet |

### 7. 可观测性与监控 (Monitor / Operate)

| 功能 | Azure DevOps | AWS | 阿里云 | 腾讯云 | 自建 / 开源 |
|------|-------------|-----|--------|--------|------------|
| 指标监控 | Monitor | CloudWatch | 云监控 | 云监控 | Prometheus + Grafana |
| 日志管理 | Log Analytics | CloudWatch Logs | SLS | CLS | Loki, ELK (Elasticsearch + Kibana) |
| APM / 链路追踪 | Application Insights | X-Ray | ARMS | 应用性能观测 | Jaeger, OpenTelemetry, SkyWalking |
| 告警通知 | Monitor Alerts | CloudWatch Alarms | 云监控告警 | 云监控告警 | AlertManager, Grafana Alerting |
| 仪表盘 | Dashboards | CloudWatch Dashboard | 云监控大屏 | 云监控 Dashboard | Grafana, Kibana |

### 8. 安全与合规 (Security)

| 功能 | Azure DevOps | AWS | 阿里云 | 腾讯云 | 自建 / 开源 |
|------|-------------|-----|--------|--------|------------|
| SAST 代码扫描 | Defender + SonarCloud | CodeGuru | 云效代码检测 | CODING 代码扫描 | SonarQube, Semgrep |
| SCA 依赖扫描 | (Defender 集成) | (第三方) | 云效依赖检测 | (第三方) | Snyk, Trivy, OWASP Dependency-Check |
| 镜像安全扫描 | Defender for Container | ECR Scan | ACR 扫描 | TCR 安全扫描 | Trivy, Clair, Grype |
| 密钥检测 | (无原生) | (无原生) | (无原生) | (无原生) | GitLeaks, TruffleHog |
| 合规审计 | Policy + Azure Policy | Config + GuardDuty | ActionTrail | 云审计 + 合规 | Open Policy Agent (OPA), Kyverno |

### 9. 流量与网关

| 功能 | Azure DevOps | AWS | 阿里云 | 腾讯云 | 自建 / 开源 |
|------|-------------|-----|--------|--------|------------|
| API 网关 | API Management | API Gateway | API 网关 | API 网关 | Kong, Traefik, Apache APISIX |
| 负载均衡 | Load Balancer | ALB / NLB | SLB | CLB | Nginx, HAProxy, Envoy |
| CDN | CDN | CloudFront | CDN | CDN | 无（需自建边缘节点）|
| DNS | Azure DNS | Route53 | DNS | DNSPod | BIND, CoreDNS, Unbound |
| 服务网格 | (Istio 集成) | App Mesh | ASM | TCM | Istio, Linkerd, Consul Connect |

### 10. 消息与事件驱动

| 功能 | Azure DevOps | AWS | 阿里云 | 腾讯云 | 自建 / 开源 |
|------|-------------|-----|--------|--------|------------|
| 消息队列 | Service Bus | SQS / SNS | RocketMQ | CMQ | RabbitMQ, Kafka, NATS |
| 事件总线 | Event Grid | EventBridge | 事件总线 | 事件总线 | Apache EventMesh |
| 工作流编排 | Logic Apps | Step Functions | Serverless Workflow | SCF 工作流 | Temporal, Camunda |

### 11. 数据与存储

| 功能 | Azure DevOps | AWS | 阿里云 | 腾讯云 | 自建 / 开源 |
|------|-------------|-----|--------|--------|------------|
| 对象存储 | Blob Storage | S3 | OSS | COS | MinIO, Ceph |
| 关系数据库 | SQL Database | RDS | RDS | CDB | PostgreSQL, MySQL, MariaDB |
| NoSQL | Cosmos DB | DynamoDB | TableStore | Tendis | MongoDB, Redis, Cassandra |
| 缓存 | Redis Cache | ElastiCache | Redis | CRedis | Redis, Memcached |

## 三、自建方案典型架构图

```
┌────────────────────────────────────────────────────────────┐
│                        自建 DevOps                           │
├────────────────────────────────────────────────────────────┤
│  GitLab / Gitea ──→ Jenkins / Drone ──→ Harbor / Nexus     │
│    (代码仓库)         (CI/CD引擎)         (制品仓库)       │
│        │                  │                   │            │
│        ↓                  ↓                   ↓            │
│  SonarQube ←─── Trivy ←── K8s (kubeadm / K3s)              │
│  (代码质量)    (安全扫描)   │    (容器编排)                │
│                            ↓                                │
│  ArgoCD ──→ Helm ──→ K8s Cluster                           │
│  (GitOps)   (打包)    │                                     │
│                        ↓                                    │
│               Prometheus + Grafana                          │
│               Loki + Tempo (监控/日志/链路)                  │
│                        ↓                                    │
│               AlertManager → 钉钉/Slack/邮件                │
│                        ↓                                    │
│                    Vault (密钥管理)                          │
└────────────────────────────────────────────────────────────┘
```

## 四、平台选择对比总结

| 维度 | Azure DevOps | AWS | 阿里云 | 腾讯云 | 自建 |
|------|-------------|-----|--------|--------|------|
| 生态完整度 | ★★★★★ | ★★★★☆ | ★★★★☆ | ★★★☆☆ | 自由组合 |
| 上手难度 | ★★☆☆☆ | ★★★☆☆ | ★★★☆☆ | ★★★☆☆ | ★★★★★ |
| 国内访问速度 | ★★★☆☆ (世纪互联) | ★☆☆☆☆ | ★★★★★ | ★★★★★ | 取决于服务器 |
| 定制灵活性 | ★★★☆☆ | ★★★★☆ | ★★★☆☆ | ★★★☆☆ | ★★★★★ |
| 运维成本 | 低 | 低-中 | 低-中 | 低-中 | 高 |
| 社区生态 | 中等 | 丰富 | 中等 | 中等 | 最丰富 |

## 五、补充建议：容易忽略的组件

以下环节在实际 DevOps 落地中经常被忽略，但对工程效能有显著提升：

| 组件 | 说明 | 推荐工具 |
|------|------|----------|
| **Feature Flag** | 功能开关，灰度发布、渐进式上线 | LaunchDarkly, Flagsmith, Unleash |
| **Chaos Engineering** | 混沌工程，主动注入故障测试韧性 | Chaos Mesh, Litmus, Gremlin |
| **Database CI/CD** | 数据库变更的版本管理与自动化迁移 | Flyway, Liquibase, Bytebase |
| **ChatOps** | 通过聊天机器人触发和查看流水线 | Hubot, Errbot, Mattermost + Webhook |
| **Backstage / 开发者门户** | 统一开发者体验，服务目录 | Backstage (Spotify), Port, Cortex |
| **费用治理** | 云成本监控和优化 | Infracost, CloudHealth, Kubecost |
| **SRE 指标体系** | SLI / SLO / SLA 定义与跟踪 | OpenSLO, Nobl9, Sloth |
| **负载测试** | 压测和性能基线 | k6, Locust, JMeter |

## 笔记
（在此记录学到的经验和实际选型决策）
