# Quick Start Guide

## Prerequisites
- Go 1.21+ installed
- Basic understanding of REST APIs

## Step 1: Setup Backend

```bash
# Navigate to backend folder
cd backend

# Install dependencies
go mod tidy

# (Optional) Set OpenAI API key for AI enrichment
export OPENAI_API_KEY="sk-..."

# Run the server
go run .
```

The server will start at `http://localhost:8080`

## Step 2: Access the Frontend

Open your browser and go to:
```
http://localhost:8080
```

You'll see the Product Feedback Tracker with:
- **Submit Form** - Enter feedback text
- **Feedback List** - See all submissions with AI analysis
- **Status Toggle** - Change from open → in-progress → resolved
- **Delete Button** - Remove feedback items

## Step 3: Test the API

### Create Feedback
```bash
curl -X POST http://localhost:8080/api/feedback \
  -H "Content-Type: application/json" \
  -d '{"text": "The app is slow"}'
```

### List Feedback
```bash
curl http://localhost:8080/api/feedback
```

### Update Status
```bash
curl -X PATCH http://localhost:8080/api/feedback/{id} \
  -H "Content-Type: application/json" \
  -d '{"status": "in-progress"}'
```

### Delete Feedback
```bash
curl -X DELETE http://localhost:8080/api/feedback/{id}
```

## Features

✅ Create feedback items  
✅ Automatic AI enrichment (sentiment, category, action summary)  
✅ Update status (open/in-progress/resolved)  
✅ Delete items  
✅ Real-time list updates (every 3 seconds)  
✅ Mobile responsive UI  

## Without OpenAI API Key?

The app works without an API key! It will use placeholder values for AI fields:
- Sentiment: neutral
- Category: Other
- Action Summary: "Review and prioritize this feedback item."

## Need Help?

- Check the `README.md` for full documentation
- API details are in the README API section
- Frontend code is in `static/index.html`
- Backend code is in `main.go`, `handlers.go`, `db.go`, `ai.go`

## Next Steps

1. Try submitting some feedback through the UI
2. Check the API responses in your browser's Network tab
3. (Optional) Set up OpenAI API key for real AI analysis
4. Explore the code and customize for your needs

## Common Issues

**Port Already in Use?**
```bash
# Use a different port
export PORT=3001
go run .
```

**Static Files Not Loading?**
- Make sure you're in the `backend` directory when running
- The `static` folder must exist in the same directory as main.go

**API Errors?**
- Check the terminal output for error messages
- Ensure CORS headers are being sent (they're configured in main.go)
