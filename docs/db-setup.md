# This is a basic doc of the dependencies and things required for a database setup


### Packages required to be installed and how they are installed 

go get github.com/jackc/pgx/v5/stdlib
go get github.com/joho/godotenv


### A command for creating empty migration files 
migrate create -ext sql -dir migrations -seq create_goals_table

### A command to migrate up (make sure to load your env in the terminal)
migrate -path migrations -database "$DATABASE_URL" up