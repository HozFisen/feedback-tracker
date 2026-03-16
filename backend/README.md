# Product Feedback Tracker

A CRUD API with AI-powered sentiment analysis and categorization for product feedback. Built with Go backend and a minimal frontend.

## Features

- ✅ **CRUD Operations**: Create, read, update, and delete feedback items
- 🤖 **AI Enrichment**: Automatic sentiment analysis, category classification, and action summary generation
- 🎨 **Minimal Frontend**: Simple, responsive UI for submitting and managing feedback
- ⚡ **Real-time Updates**: Auto-refresh feedback list every 3 seconds
- 📱 **Mobile Responsive**: Works on desktop and mobile devices

## Project Structure

```
backend/
├── main.go           # Entry point and route setup
├── models.go         # Data structures
├── handlers.go       # API endpoint handlers
├── db.go             # In-memory database
├── ai.go             # AI enrichment with OpenAI
├── errors.go         # Custom error definitions
├── go.mod            # Go module dependencies
├── go.sum            # Dependency checksums
└── static/
    └── index.html    # Frontend (HTML + CSS + JS)
```

## API Endpoints

### Base URL
```
http://localhost:8080/api
```

### Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST   | `/feedback` | Create new feedback item |
| GET    | `/feedback` | List all feedback items |
| GET    | `/feedback/:id` | Get specific feedback item |
| PATCH  | `/feedback/:id` | Update feedback status |
| DELETE | `/feedback/:id` | Delete feedback item |

### Data Model

Each feedback item contains:
```json
{
  "id": "uuid-string",
  "text": "feedback text",
  "status": "open|in-progress|resolved",
  "sentiment": "positive|negative|neutral",
  "category": "Bug|Feature|UX|Performance|Other",
  "action_summary": "one-sentence recommended action",
  "created_at": "ISO-8601 timestamp",
  "updated_at": "ISO-8601 timestamp"
}
```

## Setup & Installation

### Prerequisites
- Go 1.21 or higher
- (Optional) OpenAI API key for AI enrichment

### Backend Setup

1. Navigate to the backend directory:
```bash
cd backend
```

2. Install dependencies:
```bash
go mod tidy
```

3. Set optional environment variables:
```bash
# For AI enrichment with OpenAI (optional)
export OPENAI_API_KEY="your-api-key-here"

# For custom port (default: 8080)
export PORT=3000
```

4. Run the server:
```bash
go run .
```

The server will start at `http://localhost:8080`

### Frontend

The frontend is served automatically at `http://localhost:8080/`

## Usage

### Creating Feedback

1. Open http://localhost:8080 in your browser
2. Enter feedback text in the textarea
3. Click "Submit Feedback"
4. The AI will automatically analyze and enrich the feedback in the background
5. The feedback will appear in the list with AI-generated sentiment, category, and action summary

### Managing Feedback

- **Update Status**: Use the status dropdown to change feedback status
- **Delete**: Click the delete button to remove a feedback item
- **Auto-refresh**: The list updates automatically every 3 seconds

## AI Enrichment

When a feedback item is created, the backend calls OpenAI's GPT-3.5-turbo model to:
1. Analyze sentiment (positive, negative, neutral)
2. Categorize feedback (Bug, Feature, UX, Performance, Other)
3. Generate a one-sentence action summary

### Without OpenAI API Key

If no `OPENAI_API_KEY` is set, the system will work in demo mode with placeholder AI values:
- Sentiment: neutral
- Category: Other
- Action Summary: "Review and prioritize this feedback item."

## Example API Usage

### Create Feedback
```bash
curl -X POST http://localhost:8080/api/feedback \
  -H "Content-Type: application/json" \
  -d '{
    "text": "The login page is confusing"
  }'
```

### List Feedback
```bash
curl http://localhost:8080/api/feedback
```

### Update Status
```bash
curl -X PATCH http://localhost:8080/api/feedback/{id} \
  -H "Content-Type: application/json" \
  -d '{
    "status": "in-progress"
  }'
```

### Delete Feedback
```bash
curl -X DELETE http://localhost:8080/api/feedback/{id}
```

## Development

### Adding a New Endpoint

1. Add handler function in `handlers.go`
2. Register route in `main.go`
3. Update API documentation

### Changing AI Provider

To use a different LLM provider:
1. Edit `ai.go` to change API endpoint and request format
2. Update the enrichment logic as needed

## Technologies Used

- **Backend**: Go with Gin web framework
- **Database**: In-memory storage with mutex synchronization
- **AI**: OpenAI API (GPT-3.5-turbo)
- **Frontend**: HTML5, CSS3, Vanilla JavaScript
- **API Communication**: RESTful with JSON

## Future Enhancements

- [ ] Add persistent database (PostgreSQL, SQLite)
- [ ] User authentication and authorization
- [ ] Feedback analytics dashboard
- [ ] Export feedback as CSV/PDF
- [ ] Webhook notifications for status changes
- [ ] Support for alternative LLM providers
- [ ] Rate limiting and pagination
- [ ] Search and filtering capabilities

## Troubleshooting

### Port Already in Use
```bash
# Use a different port
export PORT=3001
go run .
```

### AI Enrichment Not Working
- Check if `OPENAI_API_KEY` is set correctly
- Verify your API key has valid credits
- Check for API rate limits

### Frontend Not Loading
- Ensure the `static` directory exists in the backend folder
- Check that the HTTP server is running on the correct port
- Clear browser cache and reload

## License

MIT License - Feel free to use and modify for your projects.
