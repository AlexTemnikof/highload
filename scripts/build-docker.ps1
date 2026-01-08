# Скрипт для сборки Docker образа (Windows / PowerShell)

$ErrorActionPreference = "Stop"

Write-Host "=========================================="
Write-Host "Сборка Docker образа go-service"
Write-Host "=========================================="

# Проверка наличия Docker
if (-not (Get-Command docker -ErrorAction SilentlyContinue)) {
    Write-Error "Ошибка: Docker не установлен"
    exit 1
}

# Сборка образа
Write-Host "Сборка образа..."
docker build -t go-service:latest .

# Проверка размера образа
$imageSize = docker images go-service:latest --format "{{.Size}}"
Write-Host "Размер образа: $imageSize"

Write-Host "=========================================="
Write-Host "Образ успешно собран: go-service:latest"
Write-Host "=========================================="

# Для Minikube — загрузка образа
if (Get-Command minikube -ErrorAction SilentlyContinue) {
    Write-Host "Обнаружен Minikube. Загрузка образа в Minikube..."
    minikube image load go-service:latest
    Write-Host "Образ загружен в Minikube"
}
