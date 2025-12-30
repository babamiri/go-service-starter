# راهنمای کامل راه‌اندازی Docker و Reload برای توسعه

این فایل مخصوص توسعه است و توضیح می‌دهد چگونه پروژه را با Docker Compose اجرا کنید تا هر تغییر در فایل‌های Go بدون نیاز به `--build` اعمال شود.

## پیش‌نیازها
- Docker Desktop نصب و در حال اجرا باشد.
- دستور `docker` و `docker compose` در ترمینال در دسترس باشد.

## فایل‌های مرتبط
- `Dockerfile` : شامل `dev` target برای توسعه و targetهای جدا برای تولید.
- `docker-compose.dev.yml` : اجرای محیط توسعه با mount کردن سورس.
- `air.toml` : پیکربندی ابزار `air` برای hot reload.
- `main.go` : اپلیکیشن روی پورت `8090` گوش می‌دهد.

## اجرای سریع (توسعه با Hot Reload)

```bash
docker compose -f docker-compose.dev.yml up
```

نکات:
- اولین اجرا اگر ایمیج وجود نداشته باشد، خودکار build انجام می‌شود.
- بعد از اولین اجرا، تغییرات کد فقط با ذخیره فایل اعمال می‌شود و نیازی به `--build` نیست.

## چگونه Reload کار می‌کند؟
1) سورس کد پروژه با volume به کانتینر mount می‌شود.
2) ابزار `air` فقط تغییرات فایل‌های `.go` را مانیتور می‌کند.
3) با هر تغییر، باینری جدید در پوشه `tmp/` ساخته می‌شود و سرویس ریستارت می‌شود.

## پورت برنامه
برنامه روی پورت `8090` اجرا می‌شود:
- داخل کانتینر: `:8090`
- روی سیستم شما: `http://localhost:8090`

اگر پورت را تغییر می‌دهید:
- مقدار `Addr` در `main.go` را عوض کنید.
- مپینگ پورت در `docker-compose.dev.yml` را هم تغییر دهید.
- در صورت نیاز، مقدار `EXPOSE` در `Dockerfile` را هم هماهنگ کنید.

## چه زمانی نیاز به Build مجدد دارید؟
در این موارد یکبار build بگیرید:
- تغییر در `Dockerfile` یا `air.toml`
- تغییر در `go.mod` (افزودن/حذف وابستگی)

دستور پیشنهادی:
```bash
docker compose -f docker-compose.dev.yml build
```

## دستورهای کاربردی
نمایش لاگ‌ها:
```bash
docker compose -f docker-compose.dev.yml logs -f
```

توقف سرویس:
```bash
docker compose -f docker-compose.dev.yml down
```

## رفع مشکل‌های رایج
- تغییرات اعمال نمی‌شود: مطمئن شوید فایل‌ها روی هاست ذخیره می‌شوند و `air.toml` وجود دارد.
- کندی در دانلود ماژول‌ها: اولین اجرا طبیعی است؛ بعد از کش شدن بهتر می‌شود.
- تولید `go.sum`: این فایل ممکن است ساخته شود و در `.gitignore` نادیده گرفته شده است.

## جمع‌بندی سریع
- اجرای توسعه فقط با `docker compose -f docker-compose.dev.yml up`
- تغییرات `.go` فوری reload می‌شوند
- جداسازی کامل dev از prod حفظ شده است

## Lesson 7: Grafana Dashboard for Prometheus Metrics

This lesson sets up Prometheus and Grafana for monitoring the Go HTTP service metrics.

### Prerequisites
- The Go app must be running separately (via `docker-compose.dev.yml`) on port 8090
- Docker Desktop must be running

### Running Prometheus and Grafana

Start the monitoring stack:

```bash
docker compose -f docker-compose.metrics.yml up
```

### Access URLs

- **Prometheus**: http://localhost:9090
- **Grafana**: http://localhost:3000
  - Username: `admin`
  - Password: `admin`

### Generating Traffic

To see metrics in the dashboard, generate some traffic to your Go app:

```bash
# Simple loop to generate requests
while true; do
  curl http://localhost:8090/hello
  sleep 0.5
done
```

Or use a one-liner:

```bash
for i in {1..100}; do curl http://localhost:8090/hello; sleep 0.5; done
```

### Dashboard

The Grafana dashboard "Go HTTP Service" is automatically provisioned and includes:
- **RPS**: Requests per second
- **Error Rate 5xx**: 5xx error rate per second
- **Latency P95**: 95th percentile latency in seconds
- **In-Flight Requests**: Current number of requests being processed

### Troubleshooting

**Linux users**: If `host.docker.internal` doesn't work on Linux, you have two options:

1. Use Docker's host gateway (Docker 20.10+):
   - Add `extra_hosts: ["host.docker.internal:host-gateway"]` to the prometheus service in `docker-compose.metrics.yml`

2. Run the Go app in the same Docker network:
   - Add the app service to `docker-compose.metrics.yml` and use `app:8090` as the target in `prometheus.yml`