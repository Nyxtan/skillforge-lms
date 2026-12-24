# SkillForge LMS

Online course catalog, enrollments, lesson progress tracking, and instructor studio.

## Run Locally

1. Copy `backend/.env.example` to `backend/.env` and configure your local MongoDB, Redis, and Cloudinary values.
2. Backend: `cd backend && go mod tidy && go run main.go`
3. Frontend: `cd frontend && npm install && npm run dev` (`http://localhost:3000`)
4. Admin Panel: `cd admin && npm install && npm run dev` (`http://localhost:3001`)

See `ISSUE_REPORT.md` for all 27 segregated Round 2 debugging challenges.
