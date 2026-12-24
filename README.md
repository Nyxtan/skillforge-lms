# SkillForge

Online learning platform where students browse courses, enroll, complete multi-lesson tracks, take graded quizzes, track completion progress, and instructors manage curricula and learner reports.

## Architecture & Ports

| Service | Stack | Local URL |
|---|---|---|
| Backend API | Go 1.24 + Chi + MongoDB + Redis + MediaAdapter | `http://localhost:5105` |
| User Frontend | React + Vite + Tailwind CSS | `http://localhost:3105` |
| Admin Panel | React + Vite + Tailwind CSS | `http://localhost:4105` |

## Quick Start

1. **Start MongoDB & Redis** via Docker Compose:
   ```bash
   docker compose up -d
   ```
2. **Configure environment files** (defaults work out of the box for local Docker + Local Media Adapter):
   ```bash
   cp backend/.env.example backend/.env
   cp frontend/.env.example frontend/.env
   cp admin/.env.example admin/.env
   ```
3. **Install dependencies & start all 3 services in one command:**
   ```bash
   npm run install-all
   npm start
   ```
   *(Or run `./start.sh`.)*

## Seeding & Resetting Fixtures

* **Automatic startup seed:** On first run against an empty MongoDB database, the backend automatically seeds 26 courses across 4 categories (plus edge-case fixtures), 4 demo accounts, sample enrollments, and 26 audit logs. Repeated restarts preserve existing user work.
* **Manual idempotent seed:** `cd backend && go run ./cmd/seed`
* **Reset dataset:** `cd backend && go run ./cmd/seed -reset`

## Demo Accounts

* **Student:** `user@demo.local` / `DemoUser@123`
* **Second Student:** `alice@demo.local` / `DemoUser@123`
* **Admin:** `admin@demo.local` / `DemoAdmin@123`
* **Super Admin:** `superadmin@demo.local` / `SuperAdmin@123`

## Media Storage Adapter (Local vs. Cloudinary)

* **Default (`MEDIA_PROVIDER=local`):** Uploads are validated and saved under `backend/uploads/` and served at `http://localhost:5105/uploads/...`. Sample seed images are bundled under `backend/assets/samples/`.
* **Cloudinary (`MEDIA_PROVIDER=cloudinary`):** Supply your own sandbox `CLOUDINARY_CLOUD_NAME`, `CLOUDINARY_API_KEY`, and `CLOUDINARY_API_SECRET` in `backend/.env` to verify real Cloudinary uploads and image transformations.

## Health Check

* `GET http://localhost:5105/api/health`
