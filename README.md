# simple-bank

End-to-end process and steps used to create and run this project

## Working with Database (Postgres + SQLC)

### Design DB Schema & Generate SQL code with dbdiagram.io
    Visit dbdiagram.io to design the table and download it as postgresql file
    Basics to know:
        Type BigSerial - Auto increment number (integers 8byte/64bit)
        [pk] - primary key
        bigint - integer
        [ref : > A.id] - referencing to the table A

### Setup Development environment
    WSL2, Go, VsCode, Docker, Make, SQLC
    Follow the internet for Linux setup for each

### Use Docker + Postgres + TablePlus to create DB schema
    Docker commands:
        1. docker ps - List all running containers
        2. docker ps -a - List all containers
        3. docker images - List all available images (hub.docker.com)
        4. docker pull postgres:12-alpine
        5. docker run --name some-postgres -p 5432:5432 -e POSTGRES_USERNAME=root POSTGRES_PASSWORD=mypassword -d postgres
            some-postgres = name of the container
            -e = set env variable
            -d = detach mode, run the container in the background
            postgres = Image name
            -p = port
        6. docker exec -it postgres12 psql -U root
            docker exec = allows us to run a specific command inside a running container
            -it = tell docker to run the command as an interactive TTV session
            postgres12 = container name
            psql = access postgres console
            -U root = to connect with root user
        7. docker exec -it postgres12 /bin/sh - access to all linux commands form ubuntu
        8. docker logs postgres12 - view container logs
        9. docker start postgres12 - Start the container
        10. docker stop postgres12 - Stops the container
        11. docker rm postgres12 - Removes the container
         
    
    Container - One instance of the application contained in the image, which is started by the docker run command. We can start multiple container from one single image.

    Port Mapping - A docker container is run in a separate virtual network, which is different from host network we are on. 

    TablePlus - GUI tool that can talk to many different kind of database engines
                Connect using the postgres name and default port 5432 and the username

### Databse Migration

    The process of managing changes to database schema over time. For example, when we need to add a new table, modify a column, add and index, or change a constraint, we use migration scripts to apply those changes. We generally maintain both UP and DOWN migrations, where UP applies the changes and DOWN rolls them back if needed.

    Tools like Golang Migrate help us version-control these changes and ensure database schema consistency across development, testing, and production environments.

    For Golang - golang-migrate library

    Steps to do migration:
        1. Visit github.com/golang-migrate and use the CLI commands to install golang migrate
        2. In the project, create a new folder - mkdir /db/migration
        3. Create first migration file inside it
            Command:
            migrate create -ext sql -dir db/migration -seq init_schema

            -ext = extention
            -seq = sequential version number of the migration files
            init_schema = migration file name
        4. This generated the following files,
            /000001_init_schema.down.sql
            /000001_init_schema.up.sql

            up script = makes forward changes to the schema
            down script = revert the changes made by up script

            When we run migrate up command - The up script files inside "db/migration" folder will be run sequentially by the order of their prefix version
            When we run migrate down command - The down script files inside "db/migrate" folder will be run sequentially by the reverse order of their prefix version
        5. Paste the postgres query we created from dbdiagram.io in the 000001_init_schema.up.sql script
        6. Write drop table queries for the tables created in the up script 
            For example:
            DROP TABLE IF EXISTS "entries"; 
        7. Run Migrate Up command. Once the migration is successfull, we should see new table called schema_migration in TablePlus containing columns version which tells us latest migration version and dirty which tells us if the last migration is failed or not.If it fails we must manually fix the issues before running any other migration.
    
    Commands:
        1. To interact with postgres server directly
            docker exec -it postgres12 /bin/sh - As we are using postgres alpine image, we don't have /bin/bash shell(Ubuntu) so use this to give access to all linux commands
        2. From inside the shell
            createdb --username=root --owner=root simple_bank
            Creates database
        3. To access it's console,
            psql simple_bank
        4. To delete the database
            dropdb simple_bank
        5. To run this from outside of the container and access the console without shell,
            docker exec -it postgres12 createdb --username=root --owner=root simple_bank
            docker exec -it postgres12 psql -U root simple_bank
        6. createdb
            docker exec -it postgres12 createdb --username=root --owner=root simple_bank
        7. dropdb
            docker exec -it postgres12 dropdb simple_bank
        8. Migrate Up
            migrate -path db/migration -database "postgresql://root:secret@localhost:5432/simple_bank?sslmode=disable" -verbose up

            root = username
            secret = password
            sslmode = as our postgres doesn't enable ssl by default, set it to disable
        9. Migrate down
            migrate -path db/migration -database "postgresql://root:secret@localhost:5432/simple_bank?sslmode=disable" -verbose down

### Generate CRUD Golang code from SQL | Compare db/sql, gorm, .sqlx & sqlc

    What is CRUD?
        C - Create
            Insert new record into the database
        R - Read 
            Select or search for records in the database
        U - Update
            Change some fields of the record in the database
        D - Delete
            Remove records from the database
    
    Ways to implement CRUD operations in Golang:
        1. database/sql - low-level standard library
            Import and use it's functions to do CRUD operations
            For example,
                var db *sql.DB
                db.QueryRowContext(ctx, "SELECT username, created_at FROM users WHERE id=?", id).Scan(&username, &created)
            This method is very fast & straightforward
            But requires, manual mapping of SQL fields to variables
            Easy to make mistakes and not caught until runtime
        2. GORM - high-level object-relational-mapping library for golang
            CRUD functions are already implemented, so very short production code, as we only need to declare the models and call the functions that GORM provided. 
            Downside: We must learn to write queries using GORM's function and learn how to declare association tags to make gorm understand the relationships between tables so that it can generate correct SQL query. 
            Runs slowly on high traffic.
        3. SQLX - Library
            Quite fast and easy to use.
            Fields mapping via query text & struct tags.
            It provides some functions like Select() or StructScan(), which will automatically scan the result into the struct fields. 
            Failures won't occur until runtime.
        4. SQLC (What we used) 
            Very fast and easy to use
            We just need to write the SQL queries and the golang CRUD codes will be automatically generated for us. 
            We simply pass the db schema and SQL query to sqlc. Each query have one comment on top of it to tell sqlc to generate the correct function signature. Then sqlc will generate idiomatic Golang code, which uses standard database/sql library. 
            Because sqlc parses the query to generate this code, any error will be before code generation. 
            Downside: Only supports Postgres. MySQL is experimental.

    Steps to use SQLC:
        1. Visit sqlc.dev. Check it's documentation for installation. Usually go get github.com/sqlc(sqlc github link)
        2. Run Commands:
            sqlc version = checks sqlc version
            sqlc init = Create an empty sqlc.yaml settings file 
        3. Go to sqlc github and select the branch with the version you've downloaded and search for settings. Copy the settings config given there and paste in the sqlc.yaml file.
                version: "2"

                sql:
                - engine: "postgresql" ---> db engine to use
                    queries: "./db/query/" --> tell sqlc where look for query files
                    schema: "./db/migration/" --> tell sqlc where look for migration files
                    gen:
                    go:
                        package: "db"
                        out: "./db/sqlc"
                        sql_package: "database/sql"
                        emit_json_tags: true  ---> Add json tags to generated structs
                        emit_prepared_queries: false ---> generate code with prepared statements
                        emit_interface: false --> Generate querier interface for the generated package
                        emit_exact_table_names: false
            4. Create account.sql inside /query folder. In sqlc github search for getting started and use simple queries listed there.
            5. Notice the commands on top of each queries. These comments will instruct SQLC how to generate the Golang function signature for this query.
            For example,
                -- name: CreateAccount :one
                    Name of the function is CreateAccount and it should return 1 single account object
            6. In terminal, run make sqlc. You should 3 newly generated files inside the ./db/sqlc folder. 
                models.go - Struct definition of 3 models, Account, Entry and Transfer.
                db.go - Contains DBTX interface, defining 4 common methods that both sql.DB and sql.Tx object has. This allows us to freely use either a db or a transaction execute a query.
                account.sql.go - We should see, the create account SQL query. CreateAccountParams struct which contains all columns we want to set(Owner, Balance, Currency). CreateAccount function returned as a method of the Query object which take context and CreateAccountParams as input and returns Account model object and error as output. We call QueryRowContext(Belongs to DBTX interface in db.go) to execute the create account SQL query.
            7. Initialize the modules with go mod init and go mod tidy.
            8. Never modify the contents in the generated files. Create new files if you want to add more code to the db package.
            9. More query sqlc comments for reference. 
                -- name: GetAccount :one
                -- name: ListAccounts :many
                    SELECT * FROM accounts
                    ORDER BY id
                    LIMIT $1 OFFSET $2;
                    We should not select all of them at once, so we do pagination. 
                    LIMIT - set the number of rows we want to get
                    OFFSET - tell postgres to skip these many rows before starting to return the results.
                -- name: UpdateAccount :one
                -- name: DeleteAccount :exec
                exec - doesn't return any data, just updates one row in the database

### Write Unit Tests for database CRUD with random data in Golang 

    1. CreateAccount - create a new test file named account_test.go inside the sqlc folder.
            Define function TestCreateAccount(t *testing.T)
    2. The CreateAccount function is defined as a method of Queries object and it requires a database connection to talk to the database. So in order to run the test setup the connection and the Queries object first in main_test.go. To create the new connection to the database, we use sql.Open() function and pass in the db driver(postgres) and db source(copy database link from the migrate command in mkae file) string. This function returns a connection object and an error. If error is nil, use the connection to create the new testQueries object testQueries = New(testDB)
            os.Exit(m.Run())
            m.Run - Start running the unit tests, this will return the exit code which tells us if the tests pass or fail. 
            os.Exit - We should report the return back to the test running via os.Exit
    3. If we run this test we will get an error "unknown driver "postgres"", because the database/sql package just provides a generic interface around SQL database. It needs to be used in conjunction with a database driver in order to talk to a specific database engine. 
    4. Search for golang lib pq in the web and go get github.com/lib/pq. Import this package in main_test.go with a underscore in front as it is not used in the code formatter  will remove it automatically.
    5. Now in the TestCreateAccount, declare new arguements. Then call account, err = testQueries.CreateAccount(context.Background(), arg)
    6. To check the test results, use testify package. go get github.com/stretchr/testify.
    7. Import the require package from testify. Call,
         require.NoError(t, err)
         require.NotEmpty(t, account)
         require.Equal()
         require.NotZero()
    8. Run the test to see if it passes. If it is passed, check in the TablePlus if the record has been created in the account table.
    9. For a better way to generate test data, create util package and add random.go. Generate random input automaticaly and import them to use in the test data. Check util package for details.
    10. To run tests as a whole check the added command in the make file for test.
            go test -v -cover ./...
    Follow these steps for other test functions too.

### A clean way to implement database transcation in Golang
    What is a db trasaction?
        A single unit of work. Often made up of multiple db operations.
        Example: Transfer $10 from Account 1 to Account 2
            5 operations,
                Create a transfer record with amount = 10
                Create an account entry with account 1 with amount = -10
                Create an account entry with account 2 with amount = +10
                Subtract 10 from the balance of account 1
                Add 10 to the balance of account 2
    Why do we need to use db transaction?
        To provide a reliable and consistent unit of work, even in case of system failure.
        To provide isolation between programs that access the database concurrently
        Inorder to acheive this, a db transaction must satisfy ACID properties.
    ACID properties:
        Atomicity(A) - Either all operations complete successfully or the transaction fails and the db is unchanged. 
        Consistency(C) - The db state must be valid after the transaction. All constraints must be satisfied.
        Isolation(I) - Concurrent transactions must not affect each other.
        Durability(D) - Data written by a successful transaction must be recorded in persistent storage.
    
    How to run SQL TX?
        BEGIN;  // Start a transaction with BEGIN statement
        ...     // Write a series of normal SQL queries(or operations)
        COMMIT; // If all of them are successful, we COMMIT the transaction to make it permanent.
        ROLLBACK; // If any query fails

    Implementation in the code:
        1. Create store.go in sqlc. Declare store stuct with provides all functions to execute db queries and transactions. 
            type Store struct{
                *Queries  //composition - All individual query functions will be available to store
                db *sql.DB // required to create new db transaction
            }
            - Each query only do 1 operation on 1 specific table, so Queries struct doesn't support trasaction. To extend it's functionality by embedding inside the Store struct. This is called composition and it's the preferred way instead of inheritance. 
            Create NewStore which creates a new store.
        2. Create a method execTx of the object Store. The idea is takes ctx and a callback function as input. This will start a new db transaction. Create a new Queries object with that transaction, and call the callback function with the created Queries, and finally commit or rollback the transaction. Refer: store.go
        3. BEGIN - First to start a new transaction we call store.db.BeginTx(ctx, &sql.TxOptions{})
            TxOptions{} - Optional. Allows us to set a custom Isolation Level of the transaction. If we don't set it explicitly, then the default isolation level of the database server will be used, which is read committed in case of Postgres.
        4. ROLLBACK - Create new transaction q := New(tx)
            err = fn(q) If error not nil then rollback the transaction. tx.Rollback()
        5. COMMIT - If all operations are successfull, commit the transaction.
            return tx.Commit()
        6. Implement TransferTx function. Refer: store.go
        7. Implement unit tests. Refer: stores_test.go

### DB transaction lock & How to handle deadlock in Golang
    TDD - Test Driven Development Approach
            We write tests first and make our current code break, then we gradually improve the code untill the tests pass. 

    1. Implement check account's balance unit test cases in stores_test.go 
    2. Goto stores.go to implement Update account's balance.
        Easy & Intuitive way to change an account's balance:
            Get that account from the database.
            Add or subtract money from it's balance.
            Update it back to the database.
            However, this is often done incorrectly without a proper locking mechanism.
            Look at the GetAccount query,
                SELECT * FROM accounts
                WHERE id = $1 LIMIT 1;
            This is a normal select statement. It doesn't block other transactions from reading the same Account record.
            To demonstrate,
                Run 2 parallel transactions in two consoles,
                    Tab 1:
                        docker exec -it postgres12 psql -U root -d simple_bank
                        BEGIN;
                        SELECT * FROM accounts WHERE id = 1; 
                        ROLLBACK;
                    Tab 2: 
                        docker exec -it postgres12 psql -U root -d simple_bank
                        BEGIN;
                        SELECT * FROM accounts WHERE id = 1; 
                        ROLLBACK;
                    Both gets the result, that is not what we want, as a transaction is in progress in tab 1
                    To fix it,
                    Tab 1:
                        BEGIN;
                        SELECT * FROM accounts WHERE id = 1 FOR UPDATE;
                        UPDATE accounts SET balance = 500 WHERE id = 1;
                        COMMIT;
                    Tab 2:
                        BEGIN;
                        SELECT * FROM accounts WHERE id = 1 FOR UPDATE;
                    We won't get result in tab 2 until the transaction is committed in tab 1
            Add new query for accounts,
                -- name: GetAccountForUpdate :one
                SELECT * FROM accounts
                WHERE id = $1 LIMIT 1
                FOR UPDATE;
            Open terminal and run make sqlc
            Update getaccount to getaccountforupdate in stores.go
            If we run the tests now, we will see a deadlock error. 
            To demonstrate deadlock,
                Tab 2:
                    docker exec -it postgres12 psql -U root -d simple_bank
                    BEGIN;
                    INSERT INTO transfers (from_account_id, to_account_id, amount) VALUES (1, 2, 10) RETURNING *;
                    INSERT INTO entries (account_id, amount) VALUES (1, -10) RETURNING *;
                Tab 1:
                    docker exec -it postgres12 psql -U root -d simple_bank
                    BEGIN;
                    INSERT INTO transfers (from_account_id, to_account_id, amount) VALUES (1, 2, 10) RETURNING *;
                    INSERT INTO entries (account_id, amount) VALUES (2, 10) RETURNING *;
                    SELECT *  FROM accounts WHERE id = 1 FOR UPDATE;

                    This query will be blocked. It is waiting for the transaction 2 to commit or rollback before continuing, which is strange as the select is from accounts table and not the transfers or entries tables. 
            To Debug,
                Browse postgres lock(https://wiki.postgresql.org/wiki/Lock_Monitoring)
                Сombination of blocked and blocking activity and run it in TablePlus
                Allows us to look for blocked queries and what is blocking them.
                Here's an alternate view of that same data that includes an idea how old the state is -- query here allows us to look for all locks in the database
                Reason: The only connection between accounts and transfer is the foreign key constraint. The from_account_id and to_account_id of transfer table are referencing the id column of the accounts table. So any update on the account ID will affect this foreign key constraint. That's why when we select an account for update, it needs to acquire a lock to prevent conflicts and ensure the consistency of the data.
            To fix,
                If we look at the UpdateAccount table, it only changes the account balance. AccountID will never be changes as it is the primary key. So if we tell postgres that we're updating only account balance not accountID, then postgres will not need to acquire transactional lock.
                For that,
                    -- name: GetAccountForUpdate :one
                    SELECT * FROM accounts
                    WHERE id = $1 LIMIT 1
                    FOR NO KEY UPDATE;
                run make sqlc and the deadlock will be fixed.
    To keep the transaction logic simple,
        Add a new query in accounts,
            -- name: AddAccountBalance :one
                UPDATE accounts
                SET balance = balance + sqlc.arg(amount) //renaming the type to amount
                WHERE id = sqlc.arg(id) //renaming the type to id
                RETURNING *;
        Remove the GetAccountForUpdate for both account1 and account2 and update the UpdateAccount to AddAccountBalance. Check the commit -m "Fix deadlock & enhance transaction functions"



### How to avoid deadlock in DB transactions?

    Locking & handling deadlock - Order matters!
    Apart from the previous deadlock scenario, it can also happen in multiple stages. 
    For example, in the TransferTx method, there's a potential deadlock scenario where we are updating the balance of the from account and the to account and we know that they both require an exclusive lock to perform the operation. 
    If there are 2 concurrent transaction involving the same pair of accounts, there might be a potential deadlock. 
    The transactions in the existing test cases is only from account 1 to account 2. If we have concurrent transactions from account 1 to account 2 and as well as account 2 to account 1, there'll be a deadlock.

    To illustrate,
        Txt 1: transfer $10 from account 1 to account 2
        BEGIN;
        UPDATE accounts SET balance - 10 WHERE id = 1 RETURNING *;
        UPDATE accounts SET balance + 10 WHERE id = 2 RETURNING *;
        ROLLBACK;
        Txt 2: transfer $10 from account 2 to account 1
        BEGIN;
        UPDATE accounts SET balance - 10 WHERE id = 2 RETURNING *;
        UPDATE accounts SET balance + 10 WHERE id = 1 RETURNING *;
        ROLLBACK;

        List all the logs:
            SELECT a.application_name,
                    l.relation::regclass,
                    l.transactionid,
                    l.mode,
                    l.locktype,
                    l.GRANTED,
                    a.usename,
                    a.query,
                    a.pid
            FROM pg_stat_activity a
            JOIN pg_locks l ON l.pid = a.pid
            WHERE a.application_name = "psql"
            ORDER BY a.pid;
        
        Deadlock occurs because these 2 concurrent transactions both need to wait for the other.
    
    Check the updated TestTransferTxDeadLock in store_test.go
    To fix,
        The reason deadlock occurs, is because of the different order in which 2 concurrent transactions update the account's balance. Where transaction 1 update account 1 from account 2 while the other transaction update account 2 before account 1.
        To avoid it - make both transactions update the accounts balance in the same order. 
        i.e.,
            Txt 1: transfer $10 from account 1 to account 2
            BEGIN;
            UPDATE accounts SET balance - 10 WHERE id = 1 RETURNING *;
            UPDATE accounts SET balance + 10 WHERE id = 2 RETURNING *;
            ROLLBACK;
            Txt 2: transfer $10 from account 2 to account 1
            BEGIN;
            UPDATE accounts SET balance + 10 WHERE id = 1 RETURNING *;
            UPDATE accounts SET balance - 10 WHERE id = 2 RETURNING *;
            ROLLBACK;
        Avoid deadlock by making sure that our application always acquire locks in a consistent order. Change the code so that it always updates the account with smaller ID first.

        Refer commit : Avoid Deadlock in DB transaction

### Transaction isolation levels & deep phenomena

    Isolation is one of the four properties of ACID
    At it's highest level, a perfect isolation ensures that all concurrent transactions will not affect each other. There are several ways a transaction can be interferred by other transactions that run simultaneously with it. This interference will cause something called "read phenomenon".

    Read Phenomena: Occurs if a database is running at a low level of isolation.
        1. Dirty Read
            A transaction reads data written by other concurrent uncommitted transaction.
        2. Non-Repeatable Read
            A transaction reads the same row twice and sees different value because it has been modified by other committed transaction.
        3. Phantom Read
            A transaction re-executes a query to find rows that satisfy a condition and sees a different set of rows, due to changes by other committed transaction.
        4. Serialization Anomaly
            The result of a group of concurrent committed transactions is impossible to achieve if we try to run them sequentially in any order without overlapping.
    
    4 Standard Isolation levels:
        American National Standards Institute - ANSI
        (Low to high)
            1. Read Uncommitted:
                Transaction in this level can see data writted by other uncommitted transactions. Thus allowing dirty read phenomenon to happen. 
            2. Read Committed:
                Transactions can only see data that has been committed by other transactions. Because of this dirty read is no longer possible.
            3. Repeatable Read:
                Ensures that the same select query will always return the same result, no matter how many times it is executed. Even if some other concurrent transactions have committed new changes that satisfy the query. 
            4. Serializable:
                Can achieve same result as if they are executed sequentially in some order, one after another without overlapping. There exists atleast one way to order these concurrent transactions, so that if we run them one by one the final result will be the same. 

#### Isolation levels in MySQL:
To find the connection between isolation levels and read phenomena, the following are some transactions with different levels of isolation in MySQL and Postgres.

    1. Setup MSQL and connect to it using docker exec
    2. To get the isolation level of the current session,
        select @@transaction_isolation;
        By default, it is Repeatable-Read, applied to this specific MySQL console session.
    3. To get Global isolation level, which is applied to all sessions when they first started,
        select @@global.transaction_isolation;
        By default, it is also Repeatable-Read
    4. To change the isolation level of current session,
        set session transaction isolation level read uncommitted;
    5. To demonstrate the read phenomena, start 2 sessions in parallel with both at read uncommitted isolation levels.
    6. To start transaction in MySQL,
        start transaction; (or) begin;
    7. If we run update query in one session (eg: update accounts set balance = balance - 10 where id = 1;), and do select query in both the sessions, we would see the balance to be updated in both the sessions even before committing the transaction. This should not be the case. We should be able see the updated balance in the session one. Only after running commit; it should be reflected in the session two. This phenomena is called **dirty read**. Happens because we are using **read uncommitted**
    8. Read committed:
        set session transaction isolation level read committed;
        This prevents dirty read phenomenon. But not Phantom read phenomena, meaning, after committing the transaction in one session, the same select statement would give different results in session two, with the updated results. It allows non-repeatable reads and phantom-read.
    9. Repeatable read: 
        set session transaction isolation level repeatable read;
        Ensures all read queries are repeatable. It always returns the same result, even if there are changes made by other committed transactions. Note: this is only on read queries. 
        For example:
            Txt 1 - select current balance --> gives 80
                    update balance - 10 where id = 1;
                    select current balance --> gives 70
                    commit;
            Txt 2 - select current balance --> gives 80
                    select current balance after the commit in Txt 1--> still gives 80
                    update balance - 10 where id = 1;
                    select current balance --> gives 60
            This won't make sense in Txt 2's pov as it doesn't know what goes on in other txts. MySQL allows the update in the Txt 2 but Postgres will throw an error during concurrent updates in repeatable read isolation levels.
    10. Serializable:
        set session transaction isolation level serializable;
        Example 1:
            Txt 1 - select * from accounts
            Txt 2 - select * from accounts
            Txt 1 - update balance - 10 where id = 1;
                    This update query will be blocked. Because the selection query in transaction 2 is blocking this update query in transaction 1. 
        MySQL implicitly converts all plain SELECT query to SELECT FOR SHARE. And a transaction that holds SELECT FOR SHARE only allows READ the rows, not UPDATE or DELETE them.
        This lock has a timeout duration. If the secound transaction doesn't commit or rollback to release the lock within that duration, we will see a lock wait timeout exceeded error. So make to use transaction retry strategy.
        Example 2:
            Txt 1 - select * from accounts where id = 1;
            Txt 2 - select * from accounts where id = 1;
            Txt 1 - update balance - 10 where id = 1;
                    update successfull
            Txt 2 - update balance - 10 where id = 1;
                    Deadlock found. Because Txt2 also needs to wait for a lock from Txt1's select query. Need to take care of possible deadlock.

| | Read Uncommitted | Read Committed | Repeatable Read | Serializable |
| --- | --- | --- | --- | --- |
| **Read Dirty** | Y | N | N | N |
| **Non-Repeatable Read** | Y | Y | N | N |
| **Phantom Read** | Y | Y | N | N |
| **Serialization Anamoly** | Y | Y | Y | N |

#### Isolation levels in Postgres:
    1. Connect to postgres using docker exec in two different sessions.
    2. To get the isolation level of the current session,
        show transaction isolation level;
        By default, it is Read Committed (One level lower than the default value in MySQL).
    3. To get Global isolation level, which is applied to all sessions when they first started,
        select @@global.transaction_isolation;
        By default, it is also Repeatable-Read
    4. To change the isolation level of current session, we can set it before transaction in MySQL, but only within the transaction in Postgres and effective on that only specific transaction.
        BEGIN;
        set transaction isolation level read uncommitted;
    5. Read uncommitted in Postgres behaves exactly the same as Read committed. So in PostGres, there's truly only 3 types of transaction isolations.
    6. Read committed:
        begin;
        set transaction isolation level read committed;
        Same as MySQL, this prevents dirty read phenomenon. But not Phantom read phenomena, meaning, after committing the transaction in one session, the same select statement would give different results in session two, with the updated results. It allows non-repeatable reads and phantom-read
    7. Repeatable read: 
        begin;
        set transaction isolation level repeatable read;
        Ensures all read queries are repeatable. It always returns the same result, even if there are changes made by other committed transactions. Note: this is only on read queries. 
        For example:
            Txt 1 - select current balance --> gives 80
                    update balance - 10 where id = 1;
                    select current balance --> gives 70
                    commit;
            Txt 2 - select current balance --> gives 80
                    select current balance after the commit in Txt 1--> still gives 80, Phantom read is prevented. 
                    update balance - 10 where id = 1;
                    Error - could not serialize access due to concurrent update
    8. How serialization anomaly occurs?
            Txt 1 - begin;
                    set transaction isolation level repeatable read;
            Txt 2 - begin;
                    set transaction isolation level repeatable read;
            Txt 1 - select * from accounts;
                    select sum(balance) from accounts;
                    insert into accounts(owner, balance, currency) values ('sum', 270, 'USD');
            If we want to do the same insert into in Txt 2, the select query there will not show us the newly inserted values in Txt 1, therefore,
            Txt 2 - select * from accounts;
                    select sum(balance) from accounts;
                    Will give value without adding the newly inserted number.
                    insert into accounts(owner, balance, currency) values ('sum', 270, 'USD');
                    commit;
            Txt 1 - commit;
            Txt 2 - select * from accounts;
                    Gives record of ('sum', 270, 'USD') twice. This is serialization anomaly. We should have one record of 270 and another with 540.
    10. Serializable:
        set transaction isolation level serializable;
        Example 1:
            Txt 1 - select * from accounts
                    select sum(balance) from accounts;
                    insert into accounts(owner, balance, currency) values ('sum', 270, 'USD');
            Txt 2 - select * from accounts
                    select sum(balance) from accounts;
                    insert into accounts(owner, balance, currency) values ('sum', 270, 'USD');
            Txt 1 - commit;
                    commit successfull
            Txt 2 - commit;
                    could not serialize due to read/write dependencies among transactions. Transaction might succeed if retried. 

| | Read Uncommitted | Read Committed | Repeatable Read | Serializable |
| --- | --- | --- | --- | --- |
| **Read Dirty** | N | N | N | N |
| **Non-Repeatable Read** | Y | Y | N | N |
| **Phantom Read** | Y | Y | N | N |
| **Serialization Anamoly** | Y | Y | Y | N |

Compare MySQL Vs Postgres
| MySQL | PostGres |
| --- | --- |
| 4 isolation levels | 3 isolation levels |
| Locking mechanism | Dependencies Detenction |
| Default Repeatable Read | Read committed |

### Setup Github actions for Golang + Postgres
    Continuous Integration or CI - To ensure the high quality of the shared code and reduce potential errors each integration is verified by an automated build and test process.

    Github actions - Service offered by Github. Like Jenkins, Travis or CircleCI.
        To usee it we should define a workflow.
    
    Workflow - An automated procedure that is made up of one or more jobs. 
        It can be triggered by 3 ways.
        1. Event - That happens on the Github repository
        2. Trigger - Setting a repeatitive schedule 
        3. Manual - Click run workflow button in UI.

    To create workflow,
        1. Add .yml in /.github/workflows
        Example: ci.yml
            # name of the workflow
            name: build-and-test
            on:
                push:
                    branches: [master]
                    # will run workflow every 15 mins
                    schedule: 
                     -cron: '*/15****'
            jobs:
                build:
                    runs-on: ubuntu-latest
        2. Inorder to run the jobs, we must specify a runner for each of them.
            Runner - A server that listens for available jobs. It will run only on job at a time.
           We can use Github hosted runner directly or specify our own self-hosted runner.
           Runners will run the jobs and reports the progress, logs, and result to GitHub.
        Example:
            jobs:
                build:  
                    # Github's hosted runner
                    runs-on: ubuntu-latest
        3. Job - A set of steps that'll be executed on the same runner. 
            Normally all jobs in the workflow run in parallel.
            Dependent Jobs runs serially.
        Example: There are 2 jobs here
            jobs:
                build:
                    runs-on: ubuntu-latest
                    steps:
                    - name: Check out code
                      uses: actions/checkout@v2
                    - name: Build server
                      run:  ./build_server.sh
                tests:
                    needs: build
                    runs-on: ubuntu-latest
                    steps:
                    - run: ./test_server.sh     
            4. Steps - Individual tasks that run serially, one after another within a job. 
                Can contain one or multiple actions. 
            5. Action - Standalone command
                Run serially within a step
                Can be reused
           

![Overall CI workflow](image.png)
    