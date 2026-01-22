# HRIS Backend

Human Resource Information System (HRIS) Backend built with Go.

## Tech Stack

- **Language**: Go 1.21+
- **Framework**: Gin
- **Database**: MySQL with GORM
- **Authentication**: JWT
- **Configuration**: Viper
- **Logging**: Zap

## Project Structure

```
hris-backend/
├── cmd/api/            # Application entry point
├── internal/
│   ├── config/         # Configuration management
│   ├── database/       # Database connection & migrations
│   ├── domain/
│   │   ├── entity/     # Database models
│   │   └── repository/ # Repository interfaces
│   ├── repository/     # Repository implementations
│   ├── service/        # Business logic
│   ├── handler/        # HTTP handlers
│   ├── middleware/     # HTTP middleware
│   ├── dto/            # Data Transfer Objects
│   └── utils/          # Utilities
├── pkg/
│   ├── logger/         # Logging package
│   └── errors/         # Error handling
└── uploads/            # File uploads directory
```

## Getting Started

### Prerequisites

- Go 1.21+
- MySQL 8.0+

### Installation

1. Clone the repository
2. Copy `.env.example` to `.env` and configure your settings:

```bash
cp .env.example .env
```

3. Create MySQL database:

```sql
CREATE DATABASE hris_db;
```

4. Install dependencies:

```bash
go mod tidy
```

5. Run the application:

```bash
go run cmd/api/main.go
```

Or using Make:

```bash
make run
```

## API Endpoints

### Authentication
- `POST /api/v1/auth/login` - User login
- `POST /api/v1/auth/register` - User registration (admin only)
- `POST /api/v1/auth/refresh` - Refresh token
- `POST /api/v1/auth/logout` - User logout
- `GET /api/v1/auth/me` - Get current user

### Employees
- `GET /api/v1/employees` - List employees
- `POST /api/v1/employees` - Create employee
- `GET /api/v1/employees/:id` - Get employee by ID
- `PUT /api/v1/employees/:id` - Update employee
- `DELETE /api/v1/employees/:id` - Delete employee
- `POST /api/v1/employees/:id/documents` - Upload document
- `GET /api/v1/employees/:id/documents` - Get documents
- `GET /api/v1/employees/:id/history` - Get history

### Attendance
- `POST /api/v1/attendances/clock-in` - Clock in
- `POST /api/v1/attendances/clock-out` - Clock out
- `GET /api/v1/attendances` - List attendances
- `GET /api/v1/attendances/summary` - Get summary
- `POST /api/v1/attendances/manual` - Manual entry (admin)

### Leave
- `GET /api/v1/leaves/types` - List leave types
- `POST /api/v1/leaves/requests` - Create leave request
- `GET /api/v1/leaves/requests` - List leave requests
- `PUT /api/v1/leaves/requests/:id/approve` - Approve request
- `PUT /api/v1/leaves/requests/:id/reject` - Reject request
- `GET /api/v1/leaves/balance` - Get leave balance
- `GET /api/v1/leaves/calendar` - Get leave calendar

### Overtime
- `GET /api/v1/overtimes/policies` - List policies
- `POST /api/v1/overtimes/requests` - Create request
- `GET /api/v1/overtimes/requests` - List requests
- `PUT /api/v1/overtimes/requests/:id/approve` - Approve
- `PUT /api/v1/overtimes/requests/:id/reject` - Reject
- `POST /api/v1/overtimes/requests/bulk-approve` - Bulk approve
- `GET /api/v1/overtimes/reports` - Get reports

### Shifts
- `GET /api/v1/shifts/types` - List shift types
- `GET /api/v1/shifts/schedules` - List schedules
- `POST /api/v1/shifts/schedules` - Create schedule
- `POST /api/v1/shifts/schedules/publish` - Publish schedules
- `POST /api/v1/shifts/swap-requests` - Create swap request
- `GET /api/v1/shifts/calendar` - Get shift calendar

### Dashboard
- `GET /api/v1/dashboard/hr` - HR dashboard
- `GET /api/v1/dashboard/manager` - Manager dashboard
- `GET /api/v1/dashboard/employee` - Employee dashboard

## Default Credentials

After running the application, a default admin user is created:

- **Email**: admin@hris.com
- **Password**: Admin123!

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| APP_ENV | Environment (development/production) | development |
| APP_PORT | Server port | 8080 |
| DB_HOST | MySQL host | localhost |
| DB_PORT | MySQL port | 3306 |
| DB_USER | MySQL user | root |
| DB_PASSWORD | MySQL password | password |
| DB_NAME | Database name | hris_db |
| JWT_SECRET | JWT secret key | - |
| JWT_ACCESS_EXPIRY | Access token expiry | 15m |
| JWT_REFRESH_EXPIRY | Refresh token expiry | 168h |

## License

MIT
