# kubectl 速查表

## 资源查看

| 命令 | 说明 |
|------|------|
| `kubectl get pods -n <ns>` | 查看 Pod |
| `kubectl get all -n <ns>` | 查看全部资源 |
| `kubectl get nodes` | 查看节点 |
| `kubectl get svc,deploy,cm,secret` | 查看多种资源 |
| `kubectl api-resources` | 列出所有资源类型 |

## 调试

| 命令 | 说明 |
|------|------|
| `kubectl logs -f <pod>` | 跟踪日志 |
| `kubectl logs -l app=myapp` | 根据标签查日志 |
| `kubectl describe pod <pod>` | 查看详情和事件 |
| `kubectl exec -it <pod> -- sh` | 进入容器 |
| `kubectl port-forward <pod> 8080:80` | 端口转发 |
| `kubectl get events --sort-by=.metadata.creationTimestamp` | 查看事件 |

## 操作

| 命令 | 说明 |
|------|------|
| `kubectl apply -f file.yaml` | 声明式创建/更新 |
| `kubectl delete -f file.yaml` | 删除资源 |
| `kubectl scale deploy/myapp --replicas=5` | 扩缩容 |
| `kubectl rollout status deploy/myapp` | 查看滚动更新状态 |
| `kubectl rollout undo deploy/myapp` | 回滚 |

## 上下文切换

```bash
kubectl config get-contexts
kubectl config use-context <name>
kubectl config set-context --namespace=prod
```
