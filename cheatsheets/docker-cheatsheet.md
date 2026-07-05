# Docker 速查表

## 容器生命周期

| 命令 | 说明 |
|------|------|
| `docker run -d -p 8080:80 nginx` | 后台运行并端口映射 |
| `docker run --rm -it ubuntu bash` | 交互式运行并自动清理 |
| `docker ps -a` | 列出所有容器 |
| `docker stop <id>` | 停止容器 |
| `docker rm <id>` | 删除容器 |
| `docker rm $(docker ps -aq)` | 删除所有容器 |

## 镜像管理

| 命令 | 说明 |
|------|------|
| `docker build -t name:tag .` | 构建镜像 |
| `docker images` | 列出镜像 |
| `docker rmi <id>` | 删除镜像 |
| `docker tag src dest:v` | 打标签 |
| `docker push repo/img:v` | 推送 |
| `docker pull repo/img:v` | 拉取 |

## 排障

| 命令 | 说明 |
|------|------|
| `docker logs -f <id>` | 跟踪日志 |
| `docker exec -it <id> bash` | 进入容器 |
| `docker inspect <id>` | 查看全部元数据 |
| `docker stats` | 实时 CPU/内存 |
| `docker system prune -a` | 清理全部未使用资源 |

## Dockerfile 指令

| 指令 | 用途 |
|------|------|
| `FROM` | 基础镜像 |
| `RUN` | 构建时执行命令 |
| `COPY` / `ADD` | 复制文件 |
| `WORKDIR` | 工作目录 |
| `EXPOSE` | 声明端口 |
| `CMD` / `ENTRYPOINT` | 启动命令 |
| `ENV` | 环境变量 |

## docker-compose.yml 示例

```yaml
version: "3.8"
services:
  web:
    build: .
    ports:
      - "8080:8080"
    depends_on:
      - db
  db:
    image: postgres:16
    environment:
      POSTGRES_DB: myapp
```
