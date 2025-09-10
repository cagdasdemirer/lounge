// MongoDB initialization script for Docker
db = db.getSiblingDB('lounge');

// Create the processed_comments collection
db.createCollection('processed_comments');

// Create indexes for better performance
db.processed_comments.createIndex({ "sentiment": 1 });
db.processed_comments.createIndex({ "channel": 1 });
db.processed_comments.createIndex({ "category": 1 });
db.processed_comments.createIndex({ "created_at": 1 });
db.processed_comments.createIndex({ "processed_at": 1 });
db.processed_comments.createIndex({ "confidence": 1 });

// Create a compound index for common queries
db.processed_comments.createIndex({ 
  "sentiment": 1, 
  "channel": 1, 
  "created_at": -1 
});

// Create a text index for comment content search
db.processed_comments.createIndex({ 
  "content": "text" 
});

print('MongoDB initialization completed for lounge database');

