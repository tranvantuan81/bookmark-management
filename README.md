# Bookmark Management

Bookmark Management là REST API viết bằng Go, dùng Gin và Redis để tạo mã rút gọn cho URL. Dự án cũng cung cấp health check và tài liệu Swagger.

## Tính năng

- Tạo mã rút gọn ngẫu nhiên gồm 7 ký tự
- Lưu URL và thời gian hết hạn trong Redis
- Kiểm tra trạng thái dịch vụ
- Tài liệu API bằng Swagger
- Unit test và integration test

## Công nghệ

- Go
- Gin
- Redis
- go-redis
- Swagger / Swag
- Testify

## Yêu cầu

- Go 1.26.1 trở lên
- Redis chạy trên `localhost:6379` hoặc một địa chỉ Redis tương thích
- `make` để chạy các lệnh tiện ích

## Cài đặt

Clone repository và tải các dependency:

```bash
git clone https://github.com/tranvantuan81/bookmark-management.git
cd bookmark-management
go mod download
```

## Cấu hình

Ứng dụng đọc cấu hình từ biến môi trường:

| Biến môi trường | Mặc định | Mô tả |
|---|---|---|
| `APP_NAME` | `bookmark_service` | Tên service |
| `APP_PORT` | `8080` | Cổng HTTP |
| `INSTANCE_ID` | UUID ngẫu nhiên | Định danh instance |
| `REDIS_ADDR` | `localhost:6379` | Địa chỉ Redis |
| `REDIS_PASSWORD` | Trống | Mật khẩu Redis |
| `REDIS_DB` | `0` | Redis database |

Ví dụ:

```bash
export APP_NAME=bookmark_service
export APP_PORT=8080
export REDIS_ADDR=localhost:6379
export REDIS_PASSWORD=
export REDIS_DB=0
```

## Chạy Redis

Trên macOS dùng Homebrew:

```bash
brew install redis
brew services start redis
```

Hoặc chạy Redis bằng Docker:

```bash
docker run --name bookmark-redis -p 6379:6379 -d redis:latest
```

Kiểm tra Redis:

```bash
redis-cli ping
```

Kết quả mong đợi là `PONG`.

## Chạy ứng dụng

```bash
make run
```

Hoặc:

```bash
go run ./cmd/api
```

API mặc định chạy tại `http://localhost:8080`.

## API

### Health check

```http
GET /health-check
```

Ví dụ:

```bash
curl http://localhost:8080/health-check
```

Phản hồi:

```json
{
  "message": "OK",
  "service_name": "bookmark_service",
  "instance_id": "<uuid>"
}
```

### Tạo mã rút gọn

```http
POST /v1/links/shorten
Content-Type: application/json
```

Body:

| Trường | Kiểu | Bắt buộc | Mô tả |
|---|---|---:|---|
| `url` | string | Có | URL hợp lệ cần lưu |
| `exp` | integer | Có | Thời gian hết hạn, từ 1 đến 604800 giây |

Ví dụ:

```bash
curl -X POST http://localhost:8080/v1/links/shorten \
  -H "Content-Type: application/json" \
  -d '{"url":"https://example.com","exp":3600}'
```

Phản hồi thành công:

```json
{
  "code": "Ab3xY9z",
  "message": "Shorten URL generated successfully"
}
```

## Swagger

Sau khi khởi động ứng dụng, truy cập:

```text
http://localhost:8080/swagger/index.html
```

Tạo lại tài liệu Swagger khi thay đổi annotation:

```bash
make swagger
```

## Test

Chạy toàn bộ test suite và sinh báo cáo coverage:

```bash
make test
```

Hoặc chạy test bằng Go:

```bash
go test ./...
```

Makefile yêu cầu coverage tối thiểu là 80%.

## Cấu trúc thư mục

```text
.
├── cmd/
│   └── api/                 # Điểm khởi động ứng dụng
├── docs/                    # Tài liệu Swagger được sinh ra
├── internal/
│   ├── api/                 # Cấu hình engine và routes
│   ├── handler/             # HTTP handlers
│   ├── repository/          # Tầng truy cập Redis
│   ├── service/             # Business logic
│   └── test/                # Integration tests
└── pkg/
    └── redis/               # Khởi tạo Redis client
```
