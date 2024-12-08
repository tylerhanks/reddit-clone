-- Simple Reddit Database SQL Schema.

-- Create the users table
DROP TABLE IF EXISTS users;
CREATE TABLE users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,        -- Unique ID for each user
    username VARCHAR(255) NOT NULL UNIQUE,     -- Username for each user (must be unique)
    --email VARCHAR(255) NOT NULL UNIQUE,        -- Email of the user (must be unique)
    password_hash INTEGER NOT NULL,       -- Hashed password (do not store plain text passwords)
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP  -- Timestamp when the user was created
    --karma INTEGER NOT NULL DEFAULT 0 -- Amount of karma this user has
);

-- Create the subreddits table
DROP TABLE IF EXISTS subreddits;
CREATE TABLE subreddits (
    id INTEGER PRIMARY KEY AUTOINCREMENT, -- Unique ID for each subreddit
    name VARCHAR(255) NOT NULL UNIQUE, -- Name of the subreddit
    description TEXT, -- The description of the subreddit
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    owner_id INTEGER NOT NULL,
    FOREIGN KEY (owner_id) REFERENCES users(id)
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

DROP TABLE IF EXISTS threads;
CREATE TABLE threads (
    id INTEGER PRIMARY KEY AUTOINCREMENT, -- Unique ID for each thread
    author_id INTEGER, -- Author of the thread (foreign key reference)
    subreddit_id INTEGER, -- Which subreddit the post belongs to (foreign key reference)
    -- Each thread has a parent_id foreign key. 
    -- If the key is 0, the thread is a top level post.
    -- If the key is not 0, the thread is a comment.
    parent_id INTEGER DEFAULT 0, -- Parent thread ID (self-referential foreign key)
    title VARCHAR(255) DEFAULT "", -- Title of the thread (optional field)
    content TEXT, -- Thread content
    upvotes INTEGER, -- Number of upvotes the thread has received
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP, -- Timestamp when the post was created
    FOREIGN KEY (author_id) REFERENCES users(id), -- Foreign key for the author
    FOREIGN KEY (subreddit_id) REFERENCES subreddits(id), -- Foreign key for the subreddit
    FOREIGN KEY (parent_id) REFERENCES threads(id) -- Foreign key for the parent thread
);

-- Create the private messages table
DROP TABLE IF EXISTS messages;
CREATE TABLE messages (
    id INTEGER PRIMARY KEY AUTOINCREMENT,         -- Unique ID for each message
    sender_id INTEGER,                             -- ID of the sender (references users table)
    receiver_id INTEGER,                           -- ID of the receiver (references users table)
    content TEXT NOT NULL,                     -- Content of the message
    sent_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,  -- Timestamp when the message was sent
    --read_at TIMESTAMP NULL,                    -- Timestamp when the message was read (nullable)
    FOREIGN KEY (sender_id) REFERENCES users(id) ON DELETE CASCADE,  -- Foreign key to users table (sender)
    FOREIGN KEY (receiver_id) REFERENCES users(id) ON DELETE CASCADE -- Foreign key to users table (receiver)
);

