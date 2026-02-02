# Grey Finance - Appointment Scheduler

A simple appointment scheduling app. Create, view, and manage appointments with a React frontend and a Go backend that talks gRPC.

## Getting Started

### Backend first

```bash
cd backend
make postgres-up   # or: docker-compose up -d postgres
make db-create     # if you're using a local PostgreSQL install
make run
```

You'll see the backend listening on:
- **gRPC** at port 50051
- **gRPC-Web** at port 8080 (so the browser can talk to it)

### Then the frontend

```bash
cd frontend
npm install
npm run dev
```

Open http://localhost:5173. The frontend proxies gRPC-Web requests to the backend, so everything should just work.

## What's in here

```
grey/
├── backend/          # Go gRPC server + gRPC-Web for browsers
│   ├── cmd/scheduler/
│   ├── internal/
│   ├── api/proto/
│   └── migrations/
├── frontend/         # React + TypeScript
    └── src/

```

## API overview

- **gRPC** (port 50051): CreateAppointment, GetAppointment, ListAppointments, DeleteAppointment, Check
- **gRPC-Web** (port 8080): Same RPCs over HTTP so the frontend can call them from the browser
