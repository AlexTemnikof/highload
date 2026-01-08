import random
import time

from locust import HttpUser, task, between, events

# =====================
# Конфигурация
# =====================
DEVICE_IDS = [f"device-{i:03d}" for i in range(1, 21)]
ANOMALY_PROBABILITY = 0.05  # 5% аномалий
LATENCY_SLA_MS = 50
TIMEOUT_SEC = 5

def generate_metric():
    is_anomaly = random.random() < ANOMALY_PROBABILITY

    cpu = random.uniform(85, 99) if is_anomaly else random.uniform(20, 70)

    return {
        "timestamp": int(time.time()),
        "device_id": random.choice(DEVICE_IDS),
        "cpu": cpu,
        "rps": random.uniform(100, 500),
        "memory": random.uniform(256, 1024),
    }

class MetricsUser(HttpUser):
    """
    Симулирует IoT-устройства,
    отправляющие метрики в highload-service
    """

    wait_time = between(0.001, 0.003)  # ≈ управляемый RPS
    host = "http://localhost:8080"

    @task(10)
    def post_metrics(self):
        metric = generate_metric()

        with self.client.post(
                "/api/metrics",
                json=metric,
                catch_response=True,
                name="/api/metrics"
        ) as response:
            # 1. HTTP-ошибки
            if response.status_code not in (200, 202):
                response.failure(f"Bad status code: {response.status_code}")
                return
            else:
                response.success()

    @task(1)
    def check_health(self):
        with self.client.get("/health", catch_response=True, name="/health") as response:
            if response.status_code != 200:
                response.failure("Healthcheck failed")
            else:
                response.success()

@events.test_start.add_listener
def on_test_start(environment, **kwargs):
    print("\n=== НАЧАЛО НАГРУЗОЧНОГО ТЕСТА ===")


@events.test_stop.add_listener
def on_test_stop(environment, **kwargs):
    print("\n=== ОКОНЧАНИЕ НАГРУЗОЧНОГО ТЕСТА ===")
