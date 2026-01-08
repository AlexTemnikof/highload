# Скрипт для развертывания в Kubernetes (Windows / PowerShell)

$ErrorActionPreference = "Stop"

$ScriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$K8sDir = Join-Path $ScriptDir ".."

Write-Host "=========================================="
Write-Host "Развертывание go-service в Kubernetes"
Write-Host "=========================================="

# Проверка наличия kubectl
if (-not (Get-Command kubectl -ErrorAction SilentlyContinue)) {
    Write-Error "Ошибка: kubectl не установлен"
    exit 1
}

# Проверка подключения к кластеру
try {
    kubectl cluster-info | Out-Null
} catch {
    Write-Error "Ошибка: Нет подключения к Kubernetes кластеру"
    Write-Host "Запустите Minikube: minikube start --cpus=2 --memory=4g"
    exit 1
}

Write-Host "1. Развертывание Redis..."
kubectl apply -f (Join-Path $K8sDir "k8s/redis-deployment.yaml")

Write-Host "2. Развертывание основного сервиса..."
kubectl apply -f (Join-Path $K8sDir "k8s/deployment.yaml")
kubectl apply -f (Join-Path $K8sDir "k8s/service.yaml")

Write-Host "3. Настройка автомасштабирования..."
kubectl apply -f (Join-Path $K8sDir "k8s/hpa.yaml")

Write-Host "4. Развертывание Prometheus..."
kubectl apply -f (Join-Path $K8sDir "k8s/prometheus-config.yaml")
kubectl apply -f (Join-Path $K8sDir "k8s/prometheus-deployment.yaml")

Write-Host "5. Развертывание Grafana..."
kubectl apply -f (Join-Path $K8sDir "k8s/grafana-deployment.yaml")

Write-Host "6. Настройка Ingress..."
kubectl apply -f (Join-Path $K8sDir "k8s/ingress.yaml")

Write-Host ""
Write-Host "=========================================="
Write-Host "Ожидание запуска подов..."
Write-Host "=========================================="

kubectl wait --for=condition=ready pod -l app=redis --timeout=120s
kubectl wait --for=condition=ready pod -l app=go-service --timeout=120s
kubectl wait --for=condition=ready pod -l app=prometheus --timeout=120s
kubectl wait --for=condition=ready pod -l app=grafana --timeout=120s

Write-Host ""
Write-Host "=========================================="
Write-Host "Развертывание завершено!"
Write-Host "=========================================="
Write-Host ""

Write-Host "Статус подов:"
kubectl get pods

Write-Host ""
Write-Host "Сервисы:"
kubectl get svc

Write-Host ""
Write-Host "HPA:"
kubectl get hpa

Write-Host ""
Write-Host "=========================================="
Write-Host "Доступ к сервисам:"
Write-Host "=========================================="
Write-Host "Highload Service: kubectl port-forward svc/highload-service 8080:80"
Write-Host "Prometheus:       kubectl port-forward svc/prometheus 9090:9090"
Write-Host "Grafana:          kubectl port-forward svc/grafana 3005:3000"
Write-Host ""
Write-Host "Или используйте Minikube service:"
Write-Host "minikube service highload-service"
Write-Host "=========================================="
