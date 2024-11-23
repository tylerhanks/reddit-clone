-- Simple Reddit Database SQL Schema.

-- Create the users table
CREATE TABLE users (
    id INT PRIMARY KEY AUTO_INCREMENT,        -- Unique ID for each user
    username VARCHAR(255) NOT NULL UNIQUE,     -- Username for each user (must be unique)
    email VARCHAR(255) NOT NULL UNIQUE,        -- Email of the user (must be unique)
    password_hash VARCHAR(255) NOT NULL,       -- Hashed password (do not store plain text passwords)
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,  -- Timestamp when the user was created
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP  -- Timestamp when the user was last updated
);

-- Create the subreddits table
CREATE TABLE subreddits (
    id INT PRIMARY KEY AUTO_INCREMENT, -- Unique ID for each subreddit
    name VARCHAR(255) NOT NULL UNIQUE, -- Name of the subreddit
    description TEXT, -- The description of the subreddit
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Create the subscriptions join table
CREATE TABLE subscriptions (
    user_id INT,                               -- ID of the user
    subreddit_id INT,                           -- ID of the magazine
    subscribed_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,  -- When the subscription was created
    PRIMARY KEY (user_id, subreddit_id),        -- Composite primary key (user + subreddit)
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,    -- Foreign key for users
    FOREIGN KEY (magazine_id) REFERENCES subreddits(id) ON DELETE CASCADE  -- Foreign key for subreddits
);

-- Create the posts table
CREATE TABLE posts (
    id INT PRIMARY KEY AUTO_INCREMENT, -- Unique ID for each post
    author_id INT, -- Author of the post (foreign key reference)
    subreddit_id INT, -- Which subreddit the post belongs to
    title VARCHAR(255), -- Title of the post
    content TEXT, -- Post content
    upvotes INT, -- Number of upvotes the post received
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP, -- Timestamp when the post was created
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP, -- Timestamp when the post was last updated
    FOREIGN KEY (author_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (subreddit_id) REFERENCES subreddits(id) ON DELETE CASCADE
);

-- Create the comments table
CREATE TABLE comments (
    id INT PRIMARY KEY AUTO_INCREMENT,  -- Unique ID for each comment
    author_id INT,                      -- Author of the comment (foreign key reference)
    parent_id INT,                      -- Parent comment ID (self-referential foreign key)
    title VARCHAR(255),                  -- Title of the comment (optional field)
    content TEXT,                        -- Content of the comment (optional field)
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,  -- Timestamp when the comment was created
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,  -- Timestamp when the comment was last updated
    upvotes INT, -- Amount of upvotes the comment received
    FOREIGN KEY (author_id) REFERENCES users(id),  -- Foreign key constraint for the author
    FOREIGN KEY (parent_id) REFERENCES comments(id)   -- Foreign key constraint for the parent thread
);


-- Create the private messages table
CREATE TABLE messages (
    id INT PRIMARY KEY AUTO_INCREMENT,         -- Unique ID for each message
    sender_id INT,                             -- ID of the sender (references users table)
    receiver_id INT,                           -- ID of the receiver (references users table)
    content TEXT NOT NULL,                     -- Content of the message
    sent_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,  -- Timestamp when the message was sent
    read_at TIMESTAMP NULL,                    -- Timestamp when the message was read (nullable)
    FOREIGN KEY (sender_id) REFERENCES users(id) ON DELETE CASCADE,  -- Foreign key to users table (sender)
    FOREIGN KEY (receiver_id) REFERENCES users(id) ON DELETE CASCADE -- Foreign key to users table (receiver)
);

---------------------
-- Comment Queries --
---------------------

-- Example recursive thread query
WITH RECURSIVE thread_hierarchy AS (
    -- Base case: Select the given thread (starting point)
    SELECT 
        id,
        author_id,
        parent_id,
        title,
        content,
        created_at,
        updated_at
    FROM threads
    WHERE parent_id = ?  -- Replace '?' with the parent thread ID you want to search for

    UNION ALL

    -- Recursive case: Select child threads of the current thread
    SELECT 
        t.id,
        t.author_id,
        t.parent_id,
        t.title,
        t.content,
        t.created_at,
        t.updated_at
    FROM threads t
    INNER JOIN thread_hierarchy th ON t.parent_id = th.id
)
SELECT 
    id,
    author_id,
    parent_id,
    title,
    content,
    created_at,
    updated_at
FROM thread_hierarchy;

--------------------------
-- Subscription Queries --
--------------------------

-- Get all subscriptions for a single user
SELECT 
    m.id AS magazine_id,
    m.name AS magazine_name,
    m.description,
    s.subscribed_at
FROM subscriptions s
JOIN magazines m ON s.magazine_id = m.id
WHERE s.user_id = 1  -- Replace 1 with the ID of the user
ORDER BY s.subscribed_at;


-- Get all users subscribed to a single subreddit
SELECT 
    u.id AS user_id,
    u.username,
    u.email,
    s.subscribed_at
FROM subscriptions s
JOIN users u ON s.user_id = u.id
WHERE s.magazine_id = 1  -- Replace 1 with the ID of the magazine
ORDER BY s.subscribed_at;

-- Subscribe a user to a subreddit
INSERT INTO subscriptions (user_id, magazine_id)
VALUES (1, 2);  -- Replace 1 with the user ID and 2 with the magazine ID

-- Unsubscribe a user from a subreddit
DELETE FROM subscriptions
WHERE user_id = 1  -- Replace 1 with the user ID
  AND magazine_id = 2;  -- Replace 2 with the magazine ID

-----------------------
-- Messaging Queries --
-----------------------

-- Send a message
INSERT INTO messages (sender_id, receiver_id, content)
VALUES (1, 2, 'Hello, how are you?');


-- Retrieve all messages between two users
SELECT 
    m.id,
    u1.username AS sender,
    u2.username AS receiver,
    m.content,
    m.sent_at,
    m.read_at
FROM messages m
JOIN users u1 ON m.sender_id = u1.id
JOIN users u2 ON m.receiver_id = u2.id
WHERE (m.sender_id = 1 AND m.receiver_id = 2) 
   OR (m.sender_id = 2 AND m.receiver_id = 1)
ORDER BY m.sent_at;


