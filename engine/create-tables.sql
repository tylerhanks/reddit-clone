-- Simple Reddit Database SQL Schema.

-- Create the users table
DROP TABLE IF EXISTS users;
CREATE TABLE users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,        -- Unique ID for each user
    username VARCHAR(255) NOT NULL UNIQUE,     -- Username for each user (must be unique)
    email VARCHAR(255) NOT NULL UNIQUE,        -- Email of the user (must be unique)
    password_hash INTEGER NOT NULL,       -- Hashed password (do not store plain text passwords)
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP  -- Timestamp when the user was created
    --updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP  -- Timestamp when the user was last updated
);

-- Create the subreddits table
DROP TABLE IF EXISTS subreddits;
CREATE TABLE subreddits (
    id INTEGER PRIMARY KEY AUTOINCREMENT, -- Unique ID for each subreddit
    name VARCHAR(255) NOT NULL UNIQUE, -- Name of the subreddit
    description TEXT, -- The description of the subreddit
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Create the subscriptions join table
DROP TABLE IF EXISTS subscriptions;
CREATE TABLE subscriptions (
    user_id INTEGER,                               -- ID of the user
    subreddit_id INTEGER,                           -- ID of the magazine
    subscribed_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,  -- When the subscription was created
    PRIMARY KEY (user_id, subreddit_id),        -- Composite primary key (user + subreddit)
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,    -- Foreign key for users
    FOREIGN KEY (subreddit_id) REFERENCES subreddits(id) ON DELETE CASCADE  -- Foreign key for subreddits
);

-- Create the posts table
DROP TABLE IF EXISTS posts;
CREATE TABLE posts (
    id INTEGER PRIMARY KEY AUTOINCREMENT, -- Unique ID for each post
    author_id INTEGER, -- Author of the post (foreign key reference)
    subreddit_id INTEGER, -- Which subreddit the post belongs to
    title VARCHAR(255), -- Title of the post
    content TEXT, -- Post content
    upvotes INTEGER, -- Number of upvotes the post received
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP, -- Timestamp when the post was created
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP, -- Timestamp when the post was last updated
    FOREIGN KEY (author_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (subreddit_id) REFERENCES subreddits(id) ON DELETE CASCADE
);

-- Create the comments table
DROP TABLE IF EXISTS comments;
CREATE TABLE comments (
    id INTEGER PRIMARY KEY AUTOINCREMENT,  -- Unique ID for each comment
    author_id INTEGER,                      -- Author of the comment (foreign key reference)
    parent_id INTEGER,                      -- Parent comment ID (self-referential foreign key)
    title VARCHAR(255),                  -- Title of the comment (optional field)
    content TEXT,                        -- Content of the comment (optional field)
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,  -- Timestamp when the comment was created
    --updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,  -- Timestamp when the comment was last updated
    upvotes INTEGER, -- Amount of upvotes the comment received
    FOREIGN KEY (author_id) REFERENCES users(id),  -- Foreign key constraINTEGER for the author
    FOREIGN KEY (parent_id) REFERENCES comments(id)   -- Foreign key constraINTEGER for the parent thread
);

-- Create the private messages table
DROP TABLE IF EXISTS messages;
CREATE TABLE messages (
    id INTEGER PRIMARY KEY AUTOINCREMENT,         -- Unique ID for each message
    sender_id INTEGER,                             -- ID of the sender (references users table)
    receiver_id INTEGER,                           -- ID of the receiver (references users table)
    content TEXT NOT NULL,                     -- Content of the message
    sent_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,  -- Timestamp when the message was sent
    read_at TIMESTAMP NULL,                    -- Timestamp when the message was read (nullable)
    FOREIGN KEY (sender_id) REFERENCES users(id) ON DELETE CASCADE,  -- Foreign key to users table (sender)
    FOREIGN KEY (receiver_id) REFERENCES users(id) ON DELETE CASCADE -- Foreign key to users table (receiver)
);

INSERT INTO users(username, email, password_hash)
VALUES('admin', 'admin@reddit.com', 'pw');

INSERT INTO subreddits(name, description)
VALUES('memes', 'The best memes on the internet!');
