package seed

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/mantrastra-567/skillforge-lms/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"golang.org/x/crypto/bcrypt"
)

func ptrTime(t time.Time) *time.Time { return &t }

func defaultVariants(basePrice float64, cap int) []models.Variant {
	second := basePrice + 15
	if basePrice == 0 {
		second = 0
	}
	return []models.Variant{
		{ID: "std", Label: "Standard", Price: basePrice, Stock: cap},
		{ID: "pro", Label: "Plus / Priority", Price: second, Stock: cap},
	}
}

func defaultLessons(title string) []models.Lesson {
	return []models.Lesson{
		{ID: "l1", Title: "1. Introduction to " + title, Duration: "12 min", Summary: "Core concepts, setup, and real-world walkthrough."},
		{ID: "l2", Title: "2. Applied Lab & Edge Cases", Duration: "18 min", Summary: "Hands-on debugging, state transitions, and verification."},
		{ID: "l3", Title: "3. Production Checklist", Duration: "15 min", Summary: "Validation, caching, and final review."},
	}
}

func defaultQuiz(title string) []models.QuizQuestion {
	return []models.QuizQuestion{
		{Prompt: "Which HTTP status code indicates a malformed resource ID in " + title + "?", Options: []string{"200 OK", "400 Bad Request", "404 Not Found", "500 Internal Server Error"}, CorrectOption: 1},
		{Prompt: "What should happen when Redis is temporarily unavailable?", Options: []string{"Panic immediately", "Degrade gracefully to MongoDB", "Return empty JSON forever", "Disable authentication"}, CorrectOption: 1},
		{Prompt: "Where should server-side pricing and ownership checks run?", Options: []string{"Browser localStorage", "CSS styles", "Backend API handlers", "Client query params"}, CorrectOption: 2},
	}
}

func EnsureSeeded(ctx context.Context, db *mongo.Database) error {
	count, err := db.Collection("items").CountDocuments(ctx, bson.M{})
	if err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	log.Println("[Seed] Empty database detected — seeding competition fixtures...")
	return SeedAll(ctx, db, false)
}

func SeedAll(ctx context.Context, db *mongo.Database, reset bool) error {
	if reset {
		for _, col := range []string{"users", "items", "records", "audit_logs"} {
			_ = db.Collection(col).Drop(ctx)
		}
	}

	now := time.Now().UTC()
	userHash, _ := bcrypt.GenerateFromPassword([]byte("DemoUser@123"), 10)
	adminHash, _ := bcrypt.GenerateFromPassword([]byte("DemoAdmin@123"), 10)
	superHash, _ := bcrypt.GenerateFromPassword([]byte("SuperAdmin@123"), 10)

	users := []models.User{
		{UserCode: "STU001", Name: "Demo Student", Email: "user@demo.local", Password: string(userHash), Role: "student", CreatedAt: now},
		{UserCode: "STU002", Name: "Alice Sharma", Email: "alice@demo.local", Password: string(userHash), Role: "student", CreatedAt: now},
		{UserCode: "ADM001", Name: "Operations Admin", Email: "admin@demo.local", Password: string(adminHash), Role: "admin", CreatedAt: now},
		{UserCode: "SUP001", Name: "Super Admin", Email: "superadmin@demo.local", Password: string(superHash), Role: "super_admin", CreatedAt: now},
	}
	for _, u := range users {
		_, _ = db.Collection("users").UpdateOne(
			ctx,
			bson.M{"email": u.Email},
			bson.M{"$setOnInsert": u},
			options.Update().SetUpsert(true),
		)
	}

	items := []models.PrimaryItem{
		{Slug: "course-01", Title: "Go Concurrency Foundations", Subtitle: "Beginner Series", Description: "Goroutines, channels & context cancellation", Category: "Beginner", Price: 49.00, Capacity: 40, Rating: 4.9, RatingCount: 11, ImageURL: "/samples/item-01.svg", Status: "active", Location: "Beginner", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), InstructorName: "Prof. Riya Kulkarni", Variants: defaultVariants(49.00, 40), Lessons: defaultLessons("Go Concurrency Foundations"), Quiz: defaultQuiz("Go Concurrency Foundations"), CreatedAt: now.Add(-time.Duration(1) * time.Hour), UpdatedAt: now},
		{Slug: "course-02", Title: "React 19 Modern Patterns", Subtitle: "Beginner Series", Description: "Hooks, state machines & clean component APIs", Category: "Beginner", Price: 39.00, Capacity: 55, Rating: 4.8, RatingCount: 12, ImageURL: "/samples/item-02.svg", Status: "active", Location: "Beginner", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), InstructorName: "Arjun Malhotra", Variants: defaultVariants(39.00, 55), Lessons: defaultLessons("React 19 Modern Patterns"), Quiz: defaultQuiz("React 19 Modern Patterns"), CreatedAt: now.Add(-time.Duration(2) * time.Hour), UpdatedAt: now},
		{Slug: "course-03", Title: "MongoDB Schema Design 101", Subtitle: "Beginner Series", Description: "Document modeling, indexes & aggregations", Category: "Beginner", Price: 45.00, Capacity: 35, Rating: 4.8, RatingCount: 13, ImageURL: "/samples/item-03.svg", Status: "active", Location: "Beginner", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), InstructorName: "Neha Deshmukh", Variants: defaultVariants(45.00, 35), Lessons: defaultLessons("MongoDB Schema Design 101"), Quiz: defaultQuiz("MongoDB Schema Design 101"), CreatedAt: now.Add(-time.Duration(3) * time.Hour), UpdatedAt: now},
		{Slug: "course-04", Title: "Git & Open-Source PR Mastery", Subtitle: "Beginner Series", Description: "Rebasing, bisecting & clean pull requests", Category: "Beginner", Price: 19.00, Capacity: 80, Rating: 4.7, RatingCount: 14, ImageURL: "/samples/item-04.svg", Status: "active", Location: "Beginner", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), InstructorName: "Siddharth Sen", Variants: defaultVariants(19.00, 80), Lessons: defaultLessons("Git & Open-Source PR Mastery"), Quiz: defaultQuiz("Git & Open-Source PR Mastery"), CreatedAt: now.Add(-time.Duration(4) * time.Hour), UpdatedAt: now},
		{Slug: "course-05", Title: "Tailwind CSS UI Systems", Subtitle: "Beginner Series", Description: "Responsive grids, dark themes & tokens", Category: "Beginner", Price: 29.00, Capacity: 60, Rating: 4.6, RatingCount: 15, ImageURL: "/samples/item-05.svg", Status: "active", Location: "Beginner", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), InstructorName: "Prof. Riya Kulkarni", Variants: defaultVariants(29.00, 60), Lessons: defaultLessons("Tailwind CSS UI Systems"), Quiz: defaultQuiz("Tailwind CSS UI Systems"), CreatedAt: now.Add(-time.Duration(5) * time.Hour), UpdatedAt: now},
		{Slug: "course-06", Title: "Free Web Debugging Bootcamp", Subtitle: "Beginner Series", Description: "Zero-cost DevTools & network trace lab", Category: "Beginner", Price: 0.00, Capacity: 100, Rating: 4.5, RatingCount: 16, ImageURL: "/samples/item-06.svg", Status: "active", Location: "Beginner", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), InstructorName: "Arjun Malhotra", Variants: defaultVariants(0.00, 100), Lessons: defaultLessons("Free Web Debugging Bootcamp"), Quiz: defaultQuiz("Free Web Debugging Bootcamp"), CreatedAt: now.Add(-time.Duration(6) * time.Hour), UpdatedAt: now},
		{Slug: "course-07", Title: "Production Redis Caching", Subtitle: "Intermediate Series", Description: "Cache-aside, sorted sets & invalidation", Category: "Intermediate", Price: 69.00, Capacity: 30, Rating: 4.9, RatingCount: 17, ImageURL: "/samples/item-07.svg", Status: "active", Location: "Intermediate", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), InstructorName: "Neha Deshmukh", Variants: defaultVariants(69.00, 30), Lessons: defaultLessons("Production Redis Caching"), Quiz: defaultQuiz("Production Redis Caching"), CreatedAt: now.Add(-time.Duration(7) * time.Hour), UpdatedAt: now},
		{Slug: "course-08", Title: "REST APIs with Go Chi", Subtitle: "Intermediate Series", Description: "Middleware, rate limiting & structured logging", Category: "Intermediate", Price: 64.00, Capacity: 32, Rating: 4.8, RatingCount: 18, ImageURL: "/samples/item-08.svg", Status: "active", Location: "Intermediate", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), InstructorName: "Siddharth Sen", Variants: defaultVariants(64.00, 32), Lessons: defaultLessons("REST APIs with Go Chi"), Quiz: defaultQuiz("REST APIs with Go Chi"), CreatedAt: now.Add(-time.Duration(8) * time.Hour), UpdatedAt: now},
		{Slug: "course-09", Title: "JWT & Session Security", Subtitle: "Intermediate Series", Description: "Token rotation, RBAC & timing-safe checks", Category: "Intermediate", Price: 59.00, Capacity: 28, Rating: 4.7, RatingCount: 19, ImageURL: "/samples/item-09.svg", Status: "active", Location: "Intermediate", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), InstructorName: "Prof. Riya Kulkarni", Variants: defaultVariants(59.00, 28), Lessons: defaultLessons("JWT & Session Security"), Quiz: defaultQuiz("JWT & Session Security"), CreatedAt: now.Add(-time.Duration(9) * time.Hour), UpdatedAt: now},
		{Slug: "course-10", Title: "Cloudinary Media Pipelines", Subtitle: "Intermediate Series", Description: "Signed uploads, MIME checks & transforms", Category: "Intermediate", Price: 49.00, Capacity: 25, Rating: 4.6, RatingCount: 20, ImageURL: "/samples/item-10.svg", Status: "active", Location: "Intermediate", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), InstructorName: "Arjun Malhotra", Variants: defaultVariants(49.00, 25), Lessons: defaultLessons("Cloudinary Media Pipelines"), Quiz: defaultQuiz("Cloudinary Media Pipelines"), CreatedAt: now.Add(-time.Duration(10) * time.Hour), UpdatedAt: now},
		{Slug: "course-11", Title: "Testing Full-Stack Apps", Subtitle: "Intermediate Series", Description: "Table-driven Go tests & Playwright E2E", Category: "Intermediate", Price: 74.00, Capacity: 24, Rating: 4.7, RatingCount: 21, ImageURL: "/samples/item-11.svg", Status: "active", Location: "Intermediate", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), InstructorName: "Neha Deshmukh", Variants: defaultVariants(74.00, 24), Lessons: defaultLessons("Testing Full-Stack Apps"), Quiz: defaultQuiz("Testing Full-Stack Apps"), CreatedAt: now.Add(-time.Duration(11) * time.Hour), UpdatedAt: now},
		{Slug: "course-12", Title: "Docker Compose for Teams", Subtitle: "Intermediate Series", Description: "Multi-container dev stacks & healthchecks", Category: "Intermediate", Price: 54.00, Capacity: 45, Rating: 4.5, RatingCount: 22, ImageURL: "/samples/item-12.svg", Status: "active", Location: "Intermediate", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), InstructorName: "Siddharth Sen", Variants: defaultVariants(54.00, 45), Lessons: defaultLessons("Docker Compose for Teams"), Quiz: defaultQuiz("Docker Compose for Teams"), CreatedAt: now.Add(-time.Duration(12) * time.Hour), UpdatedAt: now},
		{Slug: "course-13", Title: "Distributed Rate Limiters", Subtitle: "Advanced Series", Description: "Sliding windows & Redis Lua atomicity", Category: "Advanced", Price: 99.00, Capacity: 20, Rating: 4.9, RatingCount: 23, ImageURL: "/samples/item-13.svg", Status: "active", Location: "Advanced", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), InstructorName: "Prof. Riya Kulkarni", Variants: defaultVariants(99.00, 20), Lessons: defaultLessons("Distributed Rate Limiters"), Quiz: defaultQuiz("Distributed Rate Limiters"), CreatedAt: now.Add(-time.Duration(13) * time.Hour), UpdatedAt: now},
		{Slug: "course-14", Title: "High-Throughput MongoDB", Subtitle: "Advanced Series", Description: "Compound indexes, explain plans & sharding", Category: "Advanced", Price: 109.00, Capacity: 18, Rating: 4.8, RatingCount: 24, ImageURL: "/samples/item-14.svg", Status: "active", Location: "Advanced", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), InstructorName: "Arjun Malhotra", Variants: defaultVariants(109.00, 18), Lessons: defaultLessons("High-Throughput MongoDB"), Quiz: defaultQuiz("High-Throughput MongoDB"), CreatedAt: now.Add(-time.Duration(14) * time.Hour), UpdatedAt: now},
		{Slug: "course-15", Title: "WebSocket Quiz Engines", Subtitle: "Advanced Series", Description: "Hub fan-out, pub/sub & backpressure", Category: "Advanced", Price: 95.00, Capacity: 22, Rating: 4.7, RatingCount: 25, ImageURL: "/samples/item-15.svg", Status: "active", Location: "Advanced", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), InstructorName: "Neha Deshmukh", Variants: defaultVariants(95.00, 22), Lessons: defaultLessons("WebSocket Quiz Engines"), Quiz: defaultQuiz("WebSocket Quiz Engines"), CreatedAt: now.Add(-time.Duration(15) * time.Hour), UpdatedAt: now},
		{Slug: "course-16", Title: "Frontend Race Conditions", Subtitle: "Advanced Series", Description: "AbortControllers, request IDs & optimistic UI", Category: "Advanced", Price: 79.00, Capacity: 26, Rating: 4.8, RatingCount: 26, ImageURL: "/samples/item-16.svg", Status: "active", Location: "Advanced", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), InstructorName: "Siddharth Sen", Variants: defaultVariants(79.00, 26), Lessons: defaultLessons("Frontend Race Conditions"), Quiz: defaultQuiz("Frontend Race Conditions"), CreatedAt: now.Add(-time.Duration(16) * time.Hour), UpdatedAt: now},
		{Slug: "course-17", Title: "Zero-Downtime Migrations", Subtitle: "Advanced Series", Description: "Expand-contract database rollouts in Go", Category: "Advanced", Price: 89.00, Capacity: 16, Rating: 4.6, RatingCount: 27, ImageURL: "/samples/item-17.svg", Status: "active", Location: "Advanced", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), InstructorName: "Prof. Riya Kulkarni", Variants: defaultVariants(89.00, 16), Lessons: defaultLessons("Zero-Downtime Migrations"), Quiz: defaultQuiz("Zero-Downtime Migrations"), CreatedAt: now.Add(-time.Duration(17) * time.Hour), UpdatedAt: now},
		{Slug: "course-18", Title: "Go Profiling & Memory Tuning", Subtitle: "Advanced Series", Description: "pprof heap analysis & GC optimization", Category: "Advanced", Price: 115.00, Capacity: 15, Rating: 4.5, RatingCount: 28, ImageURL: "/samples/item-18.svg", Status: "active", Location: "Advanced", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), InstructorName: "Arjun Malhotra", Variants: defaultVariants(115.00, 15), Lessons: defaultLessons("Go Profiling & Memory Tuning"), Quiz: defaultQuiz("Go Profiling & Memory Tuning"), CreatedAt: now.Add(-time.Duration(18) * time.Hour), UpdatedAt: now},
		{Slug: "course-19", Title: "Multi-Tenant SaaS Design", Subtitle: "Architecture Series", Description: "Slug routing, isolation & RBAC matrices", Category: "Architecture", Price: 129.00, Capacity: 20, Rating: 4.9, RatingCount: 29, ImageURL: "/samples/item-19.svg", Status: "active", Location: "Architecture", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), InstructorName: "Neha Deshmukh", Variants: defaultVariants(129.00, 20), Lessons: defaultLessons("Multi-Tenant SaaS Design"), Quiz: defaultQuiz("Multi-Tenant SaaS Design"), CreatedAt: now.Add(-time.Duration(19) * time.Hour), UpdatedAt: now},
		{Slug: "course-20", Title: "Event-Driven Microservices", Subtitle: "Architecture Series", Description: "Outbox pattern, idempotency & retries", Category: "Architecture", Price: 139.00, Capacity: 18, Rating: 4.8, RatingCount: 30, ImageURL: "/samples/item-20.svg", Status: "active", Location: "Architecture", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), InstructorName: "Siddharth Sen", Variants: defaultVariants(139.00, 18), Lessons: defaultLessons("Event-Driven Microservices"), Quiz: defaultQuiz("Event-Driven Microservices"), CreatedAt: now.Add(-time.Duration(20) * time.Hour), UpdatedAt: now},
		{Slug: "course-21", Title: "Observability & Tracing", Subtitle: "Architecture Series", Description: "Structured logs, metrics & SLO alerts", Category: "Architecture", Price: 85.00, Capacity: 25, Rating: 4.7, RatingCount: 31, ImageURL: "/samples/item-21.svg", Status: "active", Location: "Architecture", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), InstructorName: "Prof. Riya Kulkarni", Variants: defaultVariants(85.00, 25), Lessons: defaultLessons("Observability & Tracing"), Quiz: defaultQuiz("Observability & Tracing"), CreatedAt: now.Add(-time.Duration(21) * time.Hour), UpdatedAt: now},
		{Slug: "course-22", Title: "API Gateway Patterns", Subtitle: "Architecture Series", Description: "CORS, timeouts & circuit breakers", Category: "Architecture", Price: 79.00, Capacity: 30, Rating: 4.6, RatingCount: 32, ImageURL: "/samples/item-22.svg", Status: "active", Location: "Architecture", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), InstructorName: "Arjun Malhotra", Variants: defaultVariants(79.00, 30), Lessons: defaultLessons("API Gateway Patterns"), Quiz: defaultQuiz("API Gateway Patterns"), CreatedAt: now.Add(-time.Duration(22) * time.Hour), UpdatedAt: now},
		{Slug: "course-23", Title: "Cloud Storage Adapters", Subtitle: "Architecture Series", Description: "Clean interface boundaries for S3/local/CDN", Category: "Architecture", Price: 69.00, Capacity: 28, Rating: 4.5, RatingCount: 33, ImageURL: "/samples/item-23.svg", Status: "active", Location: "Architecture", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), InstructorName: "Neha Deshmukh", Variants: defaultVariants(69.00, 28), Lessons: defaultLessons("Cloud Storage Adapters"), Quiz: defaultQuiz("Cloud Storage Adapters"), CreatedAt: now.Add(-time.Duration(23) * time.Hour), UpdatedAt: now},
		{Slug: "course-24", Title: "Full-Cohort 0-Seats Workshop", Subtitle: "Advanced Series", Description: "Zero remaining seats capacity fixture", Category: "Advanced", Price: 89.00, Capacity: 0, Rating: 4.1, RatingCount: 34, ImageURL: "/samples/item-24.svg", Status: "active", Location: "Advanced", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), InstructorName: "Siddharth Sen", Variants: defaultVariants(89.00, 0), Lessons: defaultLessons("Full-Cohort 0-Seats Workshop"), Quiz: defaultQuiz("Full-Cohort 0-Seats Workshop"), CreatedAt: now.Add(-time.Duration(24) * time.Hour), UpdatedAt: now},
		{Slug: "course-25", Title: "Expired Winter 2025 Cohort", Subtitle: "Beginner Series", Description: "Past enrollment deadline fixture", Category: "Beginner", Price: 49.00, Capacity: 20, Rating: 4.0, RatingCount: 35, ImageURL: "/samples/item-25.svg", Status: "expired", Location: "Beginner", ExpiresAt: ptrTime(now.AddDate(0, 0, -7)), InstructorName: "Prof. Riya Kulkarni", Variants: defaultVariants(49.00, 20), Lessons: defaultLessons("Expired Winter 2025 Cohort"), Quiz: defaultQuiz("Expired Winter 2025 Cohort"), CreatedAt: now.Add(-time.Duration(25) * time.Hour), UpdatedAt: now},
		{Slug: "course-26", Title: "GraphQL vs REST Tradeoffs", Subtitle: "Architecture Series", Description: "Schema design, caching & N+1 mitigation", Category: "Architecture", Price: 75.00, Capacity: 22, Rating: 4.4, RatingCount: 36, ImageURL: "", Status: "active", Location: "Architecture", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), InstructorName: "Arjun Malhotra", Variants: defaultVariants(75.00, 22), Lessons: defaultLessons("GraphQL vs REST Tradeoffs"), Quiz: defaultQuiz("GraphQL vs REST Tradeoffs"), CreatedAt: now.Add(-time.Duration(26) * time.Hour), UpdatedAt: now},
	}

	for _, item := range items {
		_, _ = db.Collection("items").UpdateOne(
			ctx,
			bson.M{"slug": item.Slug},
			bson.M{"$setOnInsert": item},
			options.Update().SetUpsert(true),
		)
	}

	var demoUser models.User
	_ = db.Collection("users").FindOne(ctx, bson.M{"email": "user@demo.local"}).Decode(&demoUser)
	var aliceUser models.User
	_ = db.Collection("users").FindOne(ctx, bson.M{"email": "alice@demo.local"}).Decode(&aliceUser)

	cur, _ := db.Collection("items").Find(ctx, bson.M{}, options.Find().SetLimit(8))
	var seededItems []models.PrimaryItem
	if cur != nil {
		_ = cur.All(ctx, &seededItems)
		cur.Close(ctx)
	}

	statuses := []string{"pending", "confirmed", "cancelled", "completed", "pending", "confirmed", "completed", "cancelled"}
	for i, it := range seededItems {
		ref := fmt.Sprintf("ENR-%04d", 1001+i)
		u := demoUser
		if i%2 == 1 {
			u = aliceUser
		}
		ci := now.AddDate(0, 0, i+1)
		co := now.AddDate(0, 0, i+3)
		score := 2
		if i == 2 {
			score = 0
		} else if i%2 == 1 {
			score = 3
		}
		rec := models.SecondaryRecord{
			ReferenceCode: ref,
			UserID:        u.ID,
			UserEmail:     u.Email,
			UserName:      u.Name,
			TargetID:      it.ID,
			TargetTitle:   it.Title,
			VariantLabel:  "Standard",
			Quantity:      1,
			UnitPrice:     it.Price,
			TotalPrice:    it.Price,
			CheckIn:       &ci,
			CheckOut:      &co,
			Status:        statuses[i%len(statuses)],
			Progress:      (i % 3) * 33,
			QuizScore:     score,
			QuizSubmitted: i%2 == 0,
			CreatedAt:     now.Add(-time.Duration(i+1) * time.Hour),
			UpdatedAt:     now,
		}
		_, _ = db.Collection("records").UpdateOne(
			ctx,
			bson.M{"referenceCode": ref},
			bson.M{"$setOnInsert": rec},
			options.Update().SetUpsert(true),
		)
	}

	auditCount, _ := db.Collection("audit_logs").CountDocuments(ctx, bson.M{})
	if auditCount == 0 {
		var logs []interface{}
		for i := 1; i <= 26; i++ {
			logs = append(logs, models.AuditLog{
				ID:         primitive.NewObjectID(),
				ActorEmail: "admin@demo.local",
				ActorRole:  "admin",
				Action:     fmt.Sprintf("seed_event_%02d", i),
				Resource:   "course",
				Details:    fmt.Sprintf("Seeded audit fixture #%02d", i),
				CreatedAt:  now.Add(-time.Duration(i) * time.Minute),
			})
		}
		_, _ = db.Collection("audit_logs").InsertMany(ctx, logs)
	}

	log.Printf("[Seed] Ready: %d items, 4 accounts, %d audit logs", len(items), 26)
	return nil
}