# 基础设施即代码 (IaC)

## 什么是 IaC

> 用代码（而非手动点击控制台）来管理和配置基础设施。
> 版本控制、代码审查、自动化——把运维按软件开发的方式来做。

## 两种模式

| 模式 | 工具 | 特点 |
|------|------|------|
| **声明式** | Terraform / ARM / CloudFormation | 描述"要什么"，工具决定怎么做 |
| **命令式** | Ansible / Pulumi (部分) / Shell | 描述"怎么做"，一步步执行 |

## 常见 IaC 工具

| 工具 | 类型 | 用途 |
|------|------|------|
| **Terraform** | 声明式 | 管理云资源（VM、网络、DB）|
| **Ansible** | 命令式（幂等）| 配置管理、应用部署 |
| **Pulumi** | 声明式 | 用通用编程语言定义云资源 |
| **CloudFormation** | 声明式 | AWS 原生 IaC |

## Terraform 工作流

```
写 .tf 文件 → terraform init → terraform plan → terraform apply
```

```hcl
resource "aws_instance" "web" {
  ami           = "ami-0c55b159cbfafe1f0"
  instance_type = "t2.micro"

  tags = {
    Name = "web-server"
  }
}
```

## 笔记
（在此记录学习和实践中的理解）
