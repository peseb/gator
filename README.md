# Installation
## Dependencies
- Postgres
- Golang

# Usage
Clone the project, then run 'go install' from root folder

## Commands
Format: 'gator "command" "args"'
Example: 
'gator register newuser'
'gator login newuser'

Available commands:

- login: Login with username
- register: Register new user
- reset: Clear users from database
- users: List users in database
- agg: Aggregate RSS feeds
- browse: Browse RSS feeds followed by user
- addfeed: Add new RSS feed
- feeds: List RSS feeds
- follow: Follow RSS feed
- unfollow: Unfollow RSS feed
- following: List feeds the logged in user is following

# Development

## Migrate db using goose:
Create migrations in sql/schema folder, then run the following command from within 'sql/schema' folder
'goose postgres "postgres://username:@localhost:5432/gator" up'

## Generate code using sqlc:
Create commands in 'sql/queries' folder, then run the following command from root folder
'sqlc generate'