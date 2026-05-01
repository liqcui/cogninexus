# CogniNexus Web Dashboard

Enterprise GPU Compute Platform - Frontend Dashboard built with Next.js, React, and TypeScript.

## Tech Stack

- **Framework**: Next.js 14 (App Router)
- **Language**: TypeScript
- **UI Library**: Ant Design 5 + Ant Design Pro Components
- **State Management**: Zustand
- **Data Fetching**: SWR + Axios
- **Charts**: ECharts
- **Workflow Visualization**: React Flow

## Features

- 🎨 Modern, responsive UI with Ant Design
- 🔐 JWT-based authentication with automatic token refresh
- 📊 Real-time dashboard with statistics and charts
- 💻 GPU resource management interface
- 🚀 Job management (training, inference, notebooks)
- 🔄 Workflow orchestration UI
- 📈 Monitoring dashboards with metrics visualization
- 💰 Billing and cost management
- 🤖 AI Gateway interface
- 🐳 Container image management
- 📋 Audit logs and compliance reporting
- 👥 User and tenant management

## Project Structure

```
web/
├── src/
│   ├── app/                  # Next.js app directory
│   │   ├── layout.tsx       # Root layout
│   │   ├── page.tsx         # Home page (redirect)
│   │   ├── login/           # Login page
│   │   └── dashboard/       # Dashboard pages
│   ├── components/          # React components
│   │   └── DashboardLayout.tsx
│   ├── services/            # API services
│   │   ├── api.ts          # API client
│   │   └── index.ts        # Service exports
│   ├── store/              # Zustand stores
│   │   └── auth.ts         # Auth state
│   ├── types/              # TypeScript types
│   │   └── index.ts        # Type definitions
│   ├── hooks/              # Custom React hooks
│   ├── utils/              # Utility functions
│   └── styles/             # Global styles
│       └── globals.css
├── package.json
├── tsconfig.json
├── next.config.js
└── README.md
```

## Getting Started

### Prerequisites

- Node.js 18+ and npm 9+
- Backend services running (see main README)

### Installation

```bash
# Navigate to web directory
cd web

# Install dependencies
npm install
```

### Environment Variables

Create a `.env.local` file in the `web` directory:

```env
NEXT_PUBLIC_API_URL=http://localhost:8080
NEXT_PUBLIC_APP_NAME=CogniNexus
NEXT_PUBLIC_APP_VERSION=0.1.0
```

### Development

```bash
# Start development server
npm run dev

# Open http://localhost:3000
```

### Build

```bash
# Build for production
npm run build

# Start production server
npm start
```

### Type Checking

```bash
# Run TypeScript type check
npm run type-check
```

### Linting

```bash
# Run ESLint
npm run lint
```

## API Integration

The frontend integrates with all 11 backend microservices:

1. **Authentication Service** (Port 8080)
   - Login/logout
   - Token management
   - User profile

2. **GPU Resource Service** (Port 8081)
   - GPU node listing
   - GPU device status
   - Utilization metrics

3. **Job Manager Service** (Port 8082)
   - Job CRUD operations
   - Job logs
   - Job statistics

4. **Scheduler Service** (Port 8083)
   - Queue management
   - Scheduling statistics

5. **Workflow Service** (Port 8084)
   - Workflow CRUD
   - DAG visualization
   - Templates

6. **Monitoring Service** (Port 8085)
   - Metrics queries
   - Alerts
   - Notification channels

7. **Billing Service** (Port 8086)
   - Usage tracking
   - Bills
   - Cost reports

8. **AI Gateway Service** (Port 8087)
   - LLM models
   - Completions
   - Recommendations

9. **Image Service** (Port 8088)
   - Registries
   - Images
   - Vulnerability scans

10. **Audit Service** (Port 8089)
    - Audit logs
    - Compliance rules
    - Violations

11. **Tenant Service** (Port 8090)
    - Tenants
    - Users
    - Roles

## Authentication Flow

1. User enters credentials on login page
2. Frontend calls `/api/v1/auth/login`
3. Backend returns JWT access token + refresh token
4. Tokens stored in localStorage
5. Access token sent in Authorization header for all requests
6. If access token expires (401), automatically refresh using refresh token
7. If refresh fails, redirect to login

## State Management

Using Zustand for global state:

- **Auth Store**: User authentication state
- Persisted to localStorage
- Auto-rehydrates on page reload

## Styling

- **Ant Design Theme**: Customizable via ConfigProvider
- **Global Styles**: CSS in `styles/globals.css`
- **Component Styles**: Inline styles with Ant Design tokens

## Future Enhancements

- [ ] Workflow visual designer (React Flow)
- [ ] Real-time GPU metrics charts (ECharts)
- [ ] Job log streaming
- [ ] Dark mode support
- [ ] Multi-language support (i18n)
- [ ] Advanced filtering and search
- [ ] Export data to CSV/PDF
- [ ] Notification system
- [ ] User preferences
- [ ] Mobile responsive improvements

## Contributing

See main project [CONTRIBUTING.md](../CONTRIBUTING.md)

## License

Apache 2.0 - See [LICENSE](../LICENSE)

---

**Status**: Phase 14 Implementation Started
**Progress**: Core framework and authentication complete
**Next**: GPU management UI, Job management UI
