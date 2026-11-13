.PHONY: up down reset logs smoke lambda ps ds storybook lint

.env:
	cp .env.example .env

up: .env           ## start everything (build on first run)
	docker compose up --build -d
	@echo ""
	@echo "Client      http://localhost:5173"
	@echo "Guest       http://localhost:5174"
	@echo "API health  http://localhost:8080/api/healthz"
	@echo "Mail (UI)   http://localhost:8025"
	@echo "S3 (API)    http://localhost:3900"

down:              ## stop, keep data
	docker compose down

reset:             ## stop and delete all local data (database and uploaded files)
	docker compose down -v

logs:
	docker compose logs -f --tail=100

ps:
	docker compose ps

smoke:             ## full end-to-end check against the local stack (needs Node 22 on the host)
	node scripts/smoke.mjs

lambda:            ## optional: run the real Lambda build with the runtime emulator on :9000
	docker compose --profile lambda up --build lambda

ds:                ## rebuild the design system (apps/design-system/dist) that client and guest use
	pnpm build:ds

storybook:         ## browse the design system on http://localhost:6006 (needs Node 22 and pnpm on the host)
	pnpm storybook

lint:              ## frontend rules for client and guest (ESLint + Stylelint, layout-only CSS)
	pnpm lint
