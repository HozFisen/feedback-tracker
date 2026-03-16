# Product Feedback Tracker - Setup & Run

## Quick Start

### Backend (Go)

```bash
cd backend

# Build
go build -o feedback-api

# Run
./feedback-api

# Or run directly
go run .
```

The backend will start on `http://localhost:8080`

**Optional**: Set OpenAI API for real AI enrichment:
```bash
export OPENAI_API_KEY="your-api-key-here"
go run .
```

Without the API key, feedback items will default to neutral sentiment and "Other" category.

### Frontend (Next.js)

In a new terminal:

```bash
cd frontend

# Install dependencies (if not already done)
npm install

# Run development server
npm run dev
```

The frontend will start on `http://localhost:3000`

## Architecture

- **Database**: In-memory storage with thread-safe access (no external DB required)
- **API**: RESTful endpoints at `/api/feedback`
- **Frontend**: Next.js React app with minimal styling
- **AI Enrichment**: Optional OpenAI integration (gracefully degrades to defaults without API key)

## API Endpoints

- `POST /api/feedback` - Create feedback item + trigger AI enrichment
- `GET /api/feedback` - List all feedback items
- `PATCH /api/feedback/:id` - Update status (open/in-progress/resolved)
- `DELETE /api/feedback/:id` - Delete feedback item

## Features

✅ Submit feedback text  
✅ Automatic AI classification (sentiment, category, action summary)  
✅ Status lifecycle (open → in-progress → resolved)  
✅ Delete feedback items  
✅ Polling UI to show AI enrichment progress  
✅ Thread-safe in-memory database  
✅ CORS enabled for frontend access  

## Data Model

Each feedback item contains:
- `id` - UUID
- `text` - Raw feedback text
- `status` - open/in-progress/resolved
- `sentiment` - positive/negative/neutral (AI-generated)
- `category` - Bug/Feature/UX/Performance/Other (AI-generated)
- `action_summary` - One-sentence recommended action (AI-generated)
- `created_at` - Timestamp
- `updated_at` - Timestamp
