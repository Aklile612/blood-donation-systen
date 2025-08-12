# BloodLink - Blood Donation System

A full-stack blood donation management platform that connects donors, blood banks, hospitals, and administrators. Built with **Go** (Gin) backend, **Nuxt 4** frontend, and **Hasura GraphQL**.

## Features

- **Donor Registration & Authentication** — Secure sign-up/login with JWT
- **Eligibility Tracking** — Automated 3-month cooldown enforcement
- **Appointment Booking** — Schedule donation appointments
- **Blood Bank Staff Dashboard** — Record donations, walk-ins, pre-screenings, lab results
- **Hospital Inventory** — Real-time blood unit inventory and transfusion logging
- **Emergency Notifications** — Broadcast urgent blood type requests
- **Admin Panel** — Manage hospitals, blood banks, staff, and emergency alerts

## Quick Start

### Backend
```bash
cd backend
cp cmd/server/.env.example cmd/server/.env
# Fill in your Hasura credentials
go run cmd/server/main.go
```

### Frontend
```bash
cd frontend
npm install
npm run dev
```

