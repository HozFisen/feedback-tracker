'use client';

import { useState, useEffect, useRef } from 'react';

interface Feedback {
  id: string;
  text: string;
  status: 'open' | 'in-progress' | 'resolved';
  sentiment: 'positive' | 'negative' | 'neutral';
  category: string;
  action_summary: string;
  created_at: string;
  updated_at: string;
}

const API_BASE = 'http://localhost:8080/api';
const ENRICHMENT_TIMEOUT = 10000; // 10 seconds max for AI enrichment
const POLL_INTERVAL = 3000; // 3 seconds between polls

export default function Home() {
  const [feedbackList, setFeedbackList] = useState<Feedback[]>([]);
  const [feedbackText, setFeedbackText] = useState('');
  const [loading, setLoading] = useState(false);
  const [enriching, setEnriching] = useState<Set<string>>(new Set());
  const [timedOutItems, setTimedOutItems] = useState<Set<string>>(new Set());
  const enrichmentTimeouts = useRef<{ [key: string]: NodeJS.Timeout }>({});
  const lastFetchRef = useRef<string>('');

  useEffect(() => {
    // Initial fetch on mount
    if (enriching.size === 0) {
      fetchFeedback();
    }

    // Cleanup timeouts on unmount
    return () => {
      Object.values(enrichmentTimeouts.current).forEach(timeout => clearTimeout(timeout));
    };
  }, []);

  useEffect(() => {
    // Only poll if we have items being enriched
    if (enriching.size === 0) {
      return;
    }

    // Poll for enrichment every 3 seconds while items are enriching
    const interval = setInterval(fetchFeedback, POLL_INTERVAL);
    return () => clearInterval(interval);
  }, [enriching]);

  const fetchFeedback = async () => {
    try {
      const res = await fetch(`${API_BASE}/feedback`);
      const data = await res.json();
      const newList = data || [];
      
      // Only update state if data actually changed (prevent flicker)
      const newHash = JSON.stringify(newList);
      if (newHash !== lastFetchRef.current) {
        lastFetchRef.current = newHash;
        setFeedbackList(newList);
        
        // Check which items have been enriched
        const nowEnriched = new Set<string>();
        enriching.forEach(id => {
          const item = newList.find(f => f.id === id);
          if (item && (item.sentiment || item.category || item.action_summary)) {
            nowEnriched.add(id);
          }
        });
        
        // Clear enriching state for completed items
        if (nowEnriched.size > 0) {
          setEnriching(prev => {
            const updated = new Set(prev);
            nowEnriched.forEach(id => updated.delete(id));
            return updated;
          });
        }
      }
    } catch (err) {
      console.error('Failed to fetch feedback:', err);
    }
  };

  const startEnrichmentTimeout = (id: string) => {
    if (enrichmentTimeouts.current[id]) {
      clearTimeout(enrichmentTimeouts.current[id]);
    }
    
    enrichmentTimeouts.current[id] = setTimeout(() => {
      setTimedOutItems(prev => new Set(prev).add(id));
      setEnriching(prev => {
        const updated = new Set(prev);
        updated.delete(id);
        return updated;
      });
      delete enrichmentTimeouts.current[id];
    }, ENRICHMENT_TIMEOUT);
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!feedbackText.trim()) return;

    setLoading(true);
    try {
      const res = await fetch(`${API_BASE}/feedback`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ text: feedbackText }),
      });

      if (res.ok) {
        const newFeedback = await res.json();
        setFeedbackText('');
        
        // Add to enriching set and start timeout
        setEnriching(prev => new Set(prev).add(newFeedback.id));
        startEnrichmentTimeout(newFeedback.id);
        
        // Fetch once to update list (but let the interval handle subsequent updates)
        await fetchFeedback();
      }
    } catch (err) {
      console.error('Failed to submit feedback:', err);
    } finally {
      setLoading(false);
    }
  };

  const updateStatus = async (id: string, newStatus: string) => {
    try {
      const res = await fetch(`${API_BASE}/feedback/${id}`, {
        method: 'PATCH',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ status: newStatus }),
      });

      if (res.ok) {
        fetchFeedback();
      }
    } catch (err) {
      console.error('Failed to update status:', err);
    }
  };

  const deleteFeedback = async (id: string) => {
    try {
      const res = await fetch(`${API_BASE}/feedback/${id}`, {
        method: 'DELETE',
      });

      if (res.ok) {
        fetchFeedback();
        setEnriching(prev => {
          const updated = new Set(prev);
          updated.delete(id);
          return updated;
        });
        setTimedOutItems(prev => {
          const updated = new Set(prev);
          updated.delete(id);
          return updated;
        });
        if (enrichmentTimeouts.current[id]) {
          clearTimeout(enrichmentTimeouts.current[id]);
          delete enrichmentTimeouts.current[id];
        }
      }
    } catch (err) {
      console.error('Failed to delete feedback:', err);
    }
  };

  return (
    <div style={{ padding: '20px', fontFamily: 'Arial, sans-serif', maxWidth: '900px', margin: '0 auto' }}>
      <h1>Product Feedback Tracker</h1>

      {/* Submit Form */}
      <form onSubmit={handleSubmit} style={{ marginBottom: '30px', padding: '15px', border: '1px solid #ddd', borderRadius: '5px' }}>
        <h2>Submit Feedback</h2>
        <textarea
          value={feedbackText}
          onChange={(e) => setFeedbackText(e.target.value)}
          placeholder="Enter your feedback..."
          style={{
            width: '100%',
            minHeight: '80px',
            padding: '10px',
            marginBottom: '10px',
            border: '1px solid #ccc',
            borderRadius: '3px',
            fontFamily: 'Arial, sans-serif',
          }}
        />
        <button
          type="submit"
          disabled={loading || !feedbackText.trim()}
          style={{
            padding: '10px 20px',
            backgroundColor: loading ? '#ccc' : '#007bff',
            color: 'white',
            border: 'none',
            borderRadius: '3px',
            cursor: loading ? 'not-allowed' : 'pointer',
          }}
        >
          {loading ? 'Submitting...' : 'Submit'}
        </button>
      </form>

      {/* Feedback List */}
      <h2>All Feedback ({feedbackList.length})</h2>
      {feedbackList.length === 0 ? (
        <p style={{ color: '#666' }}>No feedback yet. Submit one to get started!</p>
      ) : (
        <div>
          {feedbackList.map((item) => {
            const isEnriching = enriching.has(item.id);
            const isTimedOut = timedOutItems.has(item.id);
            const hasEnrichment = !!(item.sentiment || item.category || item.action_summary);
            
            return (
            <div
              key={item.id}
              style={{
                padding: '15px',
                marginBottom: '15px',
                border: '1px solid #e0e0e0',
                borderRadius: '5px',
                backgroundColor: isEnriching ? '#fffacd' : '#f9f9f9',
                opacity: isTimedOut ? 0.8 : 1,
              }}
            >
              <p style={{ margin: '0 0 10px 0', fontWeight: 'bold' }}>{item.text}</p>

              {/* AI Fields */}
              <div style={{ fontSize: '14px', marginBottom: '10px', color: '#555' }}>
                {isTimedOut && !hasEnrichment ? (
                  <div style={{ padding: '10px', backgroundColor: '#f8d7da', border: '1px solid #f5c6cb', borderRadius: '3px', color: '#721c24', marginBottom: '10px' }}>
                    ⚠️ AI enrichment unavailable - using default values
                  </div>
                ) : (
                  <>
                    {item.sentiment ? (
                      <div style={{ marginBottom: '5px' }}>
                        <strong>Sentiment:</strong> <span style={{ color: item.sentiment === 'positive' ? 'green' : item.sentiment === 'negative' ? 'red' : 'orange' }}>{item.sentiment}</span>
                      </div>
                    ) : isEnriching ? (
                      <div style={{ marginBottom: '5px', color: '#aaa' }}>
                        <strong>Sentiment:</strong> <em>processing...</em>
                      </div>
                    ) : isTimedOut ? (
                      <div style={{ marginBottom: '5px' }}>
                        <strong>Sentiment:</strong> <span style={{ color: 'orange' }}>neutral (default)</span>
                      </div>
                    ) : null}

                    {item.category ? (
                      <div style={{ marginBottom: '5px' }}>
                        <strong>Category:</strong> {item.category}
                      </div>
                    ) : isEnriching ? (
                      <div style={{ marginBottom: '5px', color: '#aaa' }}>
                        <strong>Category:</strong> <em>processing...</em>
                      </div>
                    ) : isTimedOut ? (
                      <div style={{ marginBottom: '5px' }}>
                        <strong>Category:</strong> <span style={{ color: '#666' }}>Other (default)</span>
                      </div>
                    ) : null}

                    {item.action_summary ? (
                      <div>
                        <strong>Action:</strong> {item.action_summary}
                      </div>
                    ) : isEnriching ? (
                      <div style={{ color: '#aaa' }}>
                        <strong>Action:</strong> <em>processing...</em>
                      </div>
                    ) : isTimedOut ? (
                      <div>
                        <strong>Action:</strong> <span style={{ color: '#666', fontStyle: 'italic' }}>Review and prioritize this feedback item.</span>
                      </div>
                    ) : null}
                  </>
                )}
              </div>

              {/* Status Toggle */}
              <div style={{ marginBottom: '10px' }}>
                <label style={{ marginRight: '10px' }}>
                  <strong>Status:</strong>
                </label>
                <select
                  value={item.status}
                  onChange={(e) => updateStatus(item.id, e.target.value)}
                  style={{
                    padding: '5px',
                    border: '1px solid #ccc',
                    borderRadius: '3px',
                    cursor: 'pointer',
                  }}
                >
                  <option value="open">Open</option>
                  <option value="in-progress">In Progress</option>
                  <option value="resolved">Resolved</option>
                </select>
              </div>

              {/* Delete Button */}
              <button
                onClick={() => deleteFeedback(item.id)}
                style={{
                  padding: '5px 15px',
                  backgroundColor: '#dc3545',
                  color: 'white',
                  border: 'none',
                  borderRadius: '3px',
                  cursor: 'pointer',
                }}
              >
                Delete
              </button>

              <div style={{ fontSize: '12px', color: '#999', marginTop: '10px' }}>
                Created: {new Date(item.created_at).toLocaleString()}
              </div>
            </div>
          );
          })}
        </div>
      )}
    </div>
  );
}
